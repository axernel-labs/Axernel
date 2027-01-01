package artifacts

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/axernel-labs/axernel/supervisor/internal/models"
)

const (
	directoryBatchSize        = 32
	maxArtifactDirectoryDepth = 32
	maxArtifactDirectories    = 1024
)

func (d *RunDirectories) DiscoverFiles(
	runID string,
	policy models.DynamicArtifactPolicy,
) ([]string, []string, error) {
	if policy.MaxFiles == nil || *policy.MaxFiles < 1 {
		return nil, nil, errors.New("missing or invalid artifact file limit")
	}

	root, err := d.openRunDirectory(runID)
	if err != nil {
		return nil, nil, fmt.Errorf("open artifact directory: %w", err)
	}
	defer func() { _ = root.Close() }()

	discovery := artifactDiscovery{maxFiles: int(*policy.MaxFiles)}
	if err := discovery.scanDirectory(root, "", 0); err != nil {
		if problem, ok := errors.AsType[artifactProblem](err); ok {
			return nil, []string{problem.Error()}, nil
		}
		return nil, nil, err
	}

	if len(discovery.files) < int(policy.MinFiles) {
		problem := fmt.Sprintf(
			"Expected at least %d artifact files. Found %d.",
			policy.MinFiles,
			len(discovery.files),
		)
		return nil, []string{problem}, nil
	}

	slices.Sort(discovery.files)
	return discovery.files, nil, nil
}

type artifactDiscovery struct {
	files       []string
	maxFiles    int
	directories int
}

func (d *artifactDiscovery) scanDirectory(
	root *os.Root,
	prefix string,
	depth int,
) error {
	directory, err := root.Open(".")
	if err != nil {
		return fmt.Errorf("open artifact directory %q: %w", prefix, err)
	}
	defer func() { _ = directory.Close() }()

	for {
		entries, err := directory.ReadDir(directoryBatchSize)
		if errors.Is(err, io.EOF) {
			return nil
		}
		if err != nil {
			return fmt.Errorf("read artifact directory %q: %w", prefix, err)
		}

		for _, entry := range entries {
			if err := d.discoverEntry(root, entry, prefix, depth); err != nil {
				return err
			}
		}
	}
}

func (d *artifactDiscovery) discoverEntry(
	root *os.Root,
	entry os.DirEntry,
	prefix string,
	depth int,
) error {
	name := entry.Name()
	relativePath := path.Join(prefix, name)

	switch {
	case !utf8.ValidString(name) || strings.Contains(name, "\\"):
		return invalidArtifact("Invalid artifact path %q.", relativePath)

	case entry.Type()&os.ModeSymlink != 0:
		return invalidArtifact(
			"Artifact %q cannot be a symbolic link.",
			relativePath,
		)

	case entry.IsDir():
		return d.scanSubdirectory(root, name, relativePath, depth+1)

	case entry.Type().IsRegular():
		return d.addFile(relativePath)

	default:
		return invalidArtifact(
			"Artifact %q must be a regular file.",
			relativePath,
		)
	}
}

func (d *artifactDiscovery) scanSubdirectory(
	parent *os.Root,
	name string,
	relativePath string,
	depth int,
) error {
	if depth > maxArtifactDirectoryDepth {
		return invalidArtifact(
			"Artifact directory %q exceeds the maximum depth of %d.",
			relativePath,
			maxArtifactDirectoryDepth,
		)
	}

	if d.directories >= maxArtifactDirectories {
		return invalidArtifact(
			"Artifact output exceeds the maximum of %d directories.",
			maxArtifactDirectories,
		)
	}

	child, err := openDirectory(parent, name)
	if err != nil {
		return fmt.Errorf("open artifact directory %q: %w", relativePath, err)
	}
	defer func() { _ = child.Close() }()

	d.directories++
	return d.scanDirectory(child, relativePath, depth)
}

func (d *artifactDiscovery) addFile(relativePath string) error {
	if len(d.files) >= d.maxFiles {
		return invalidArtifact(
			"Artifact file limit exceeded (maximum %d). Remove extra files and submit again.",
			d.maxFiles,
		)
	}

	d.files = append(d.files, relativePath)
	return nil
}

type artifactProblem string

func (p artifactProblem) Error() string {
	return string(p)
}

func invalidArtifact(format string, args ...any) error {
	return artifactProblem(fmt.Sprintf(format, args...))
}
