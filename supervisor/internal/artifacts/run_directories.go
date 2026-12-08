package artifacts

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

const runDirectoryMode os.FileMode = 0755

type RunDirectoriesSpec struct {
	Root     string
	OwnerUID int
	OwnerGID int
}

// RunDirectories gives each run its own artifact directory under Root, so a
// run's declared files can only come from that run while earlier runs' files
// stay readable in the session.
type RunDirectories struct {
	root     string
	ownerUID int
	ownerGID int
}

func NewRunDirectories(spec RunDirectoriesSpec) *RunDirectories {
	return &RunDirectories{root: spec.Root, ownerUID: spec.OwnerUID, ownerGID: spec.OwnerGID}
}

func IsRunDirectoryName(runID string) bool {
	return strings.TrimSpace(runID) != "" &&
		runID != "." &&
		filepath.IsLocal(runID) &&
		filepath.Base(runID) == runID &&
		!strings.ContainsRune(runID, 0)
}

func (d *RunDirectories) PrepareRoot() error {
	if err := os.MkdirAll(d.root, runDirectoryMode); err != nil {
		return err
	}
	root, err := d.openArtifactRoot()
	if err != nil {
		return err
	}
	defer root.Close()
	return d.setOwnerAndMode(root)
}

func (d *RunDirectories) Prepare(runID string) (string, error) {
	if !IsRunDirectoryName(runID) {
		return "", fmt.Errorf("invalid artifact directory name for run %q", runID)
	}
	root, err := d.openArtifactRoot()
	if err != nil {
		return "", fmt.Errorf("open artifact root for run %s: %w", runID, err)
	}
	defer root.Close()

	if err := root.Mkdir(runID, runDirectoryMode); err != nil && !errors.Is(err, os.ErrExist) {
		return "", fmt.Errorf("create artifact directory for run %s: %w", runID, err)
	}
	directory, err := openDirectory(root, runID)
	if err != nil {
		return "", fmt.Errorf("open artifact directory for run %s: %w", runID, err)
	}
	defer directory.Close()
	if err := d.setOwnerAndMode(directory); err != nil {
		return "", fmt.Errorf("prepare artifact directory for run %s: %w", runID, err)
	}
	return filepath.Join(d.root, runID), nil
}

func (d *RunDirectories) openRunDirectory(runID string) (*os.Root, error) {
	if !IsRunDirectoryName(runID) {
		return nil, fmt.Errorf("invalid artifact directory name for run %q", runID)
	}
	root, err := d.openArtifactRoot()
	if err != nil {
		return nil, err
	}
	defer root.Close()
	return openDirectory(root, runID)
}

func (d *RunDirectories) openArtifactRoot() (*os.Root, error) {
	parent, err := os.OpenRoot(filepath.Dir(d.root))
	if err != nil {
		return nil, err
	}
	defer parent.Close()
	return openDirectory(parent, filepath.Base(d.root))
}

func openDirectory(parent *os.Root, name string) (*os.Root, error) {
	info, err := parent.Lstat(name)
	if err != nil {
		return nil, err
	}
	if !info.IsDir() {
		return nil, fmt.Errorf("%q must be a directory", name)
	}
	directory, err := parent.OpenRoot(name)
	if err != nil {
		return nil, err
	}
	openedInfo, err := directory.Stat(".")
	if err == nil && os.SameFile(info, openedInfo) {
		return directory, nil
	}
	_ = directory.Close()
	if err != nil {
		return nil, err
	}
	return nil, fmt.Errorf("directory %q changed while opening", name)
}

func (d *RunDirectories) setOwnerAndMode(directory *os.Root) error {
	if err := directory.Chown(".", d.ownerUID, d.ownerGID); err != nil {
		return fmt.Errorf("set artifact directory owner: %w", err)
	}
	if err := directory.Chmod(".", runDirectoryMode); err != nil {
		return fmt.Errorf("set artifact directory permissions: %w", err)
	}
	return nil
}
