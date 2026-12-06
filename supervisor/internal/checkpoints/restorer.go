package checkpoints

import (
	"archive/tar"
	"cmp"
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/mholt/archives"
)

type RestoreSpec struct {
	CheckpointPath     string
	WorkspaceDirectory string
	SessionDirectory   string
	RunnerUID          int
	RunnerGID          int
}

type Restorer interface {
	Restore(ctx context.Context, spec RestoreSpec) error
}

type filesystemRestorer struct{}

func NewFilesystemRestorer() Restorer {
	return &filesystemRestorer{}
}

func (r *filesystemRestorer) Restore(ctx context.Context, spec RestoreSpec) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if err := validateRestoreDestinations(spec); err != nil {
		return err
	}
	checkpointFile, err := os.Open(spec.CheckpointPath)
	if err != nil {
		return fmt.Errorf("open checkpoint: %w", err)
	}
	defer checkpointFile.Close()
	gzipFormat := archives.Gz{}
	tarContents, err := gzipFormat.OpenReader(checkpointFile)
	if err != nil {
		return fmt.Errorf("open checkpoint gzip: %w", err)
	}
	defer tarContents.Close()

	destinations, err := openRestoreDestinations(spec)
	if err != nil {
		return err
	}
	defer closeRestoreDestinations(destinations)

	if err := restoreEntries(ctx, tarContents, destinations, spec); err != nil {
		return fmt.Errorf("restore checkpoint: %w", err)
	}

	if err := verifyCheckpointChecksum(tarContents); err != nil {
		return err
	}

	for _, name := range []string{"workspace", "sessions"} {
		if err := destinations[name].applyDirectoryOwnershipAndPermissions(); err != nil {
			return fmt.Errorf("apply %s directory ownership and permissions: %w", name, err)
		}
	}
	return ctx.Err()
}

func validateRestoreDestinations(spec RestoreSpec) error {
	workspace, err := resolveRestorePath(spec.WorkspaceDirectory)
	if err != nil {
		return err
	}
	sessions, err := resolveRestorePath(spec.SessionDirectory)
	if err != nil {
		return err
	}
	archive, err := filepath.EvalSymlinks(spec.CheckpointPath)
	if err != nil {
		return fmt.Errorf("resolve checkpoint path: %w", err)
	}
	archive, err = filepath.Abs(archive)
	if err != nil {
		return err
	}
	if isPathInsideDirectory(workspace, sessions) || isPathInsideDirectory(sessions, workspace) {
		return fmt.Errorf("workspace and session destinations must not overlap")
	}
	for _, directory := range []string{workspace, sessions} {
		if isPathInsideDirectory(directory, archive) {
			return fmt.Errorf("checkpoint must be outside restore destinations")
		}
		if err := requireEmptyRestoreDirectory(directory); err != nil {
			return err
		}
	}
	return nil
}

func requireEmptyRestoreDirectory(directory string) error {
	entries, err := os.ReadDir(directory)
	if errors.Is(err, fs.ErrNotExist) {
		return nil // Missing destinations are created during restoration.
	}
	if err != nil {
		return fmt.Errorf("inspect restore destination %q: %w", directory, err)
	}
	if len(entries) != 0 {
		return fmt.Errorf("restore destination %q must be empty", directory)
	}
	return nil
}

func verifyCheckpointChecksum(tarContents io.Reader) error {
	// Read past tar's end marker so the gzip reader checks its final checksum.
	if _, err := io.Copy(io.Discard, tarContents); err != nil {
		return fmt.Errorf("verify checkpoint gzip: %w", err)
	}
	return nil
}

// Resolve existing ancestors too, so missing destinations cannot overlap through symlinks.
func resolveRestorePath(path string) (string, error) {
	absolute, err := filepath.Abs(path)
	if err != nil {
		return "", err
	}
	resolved, err := filepath.EvalSymlinks(absolute)
	if err == nil {
		return resolved, nil
	}
	if !errors.Is(err, fs.ErrNotExist) {
		return "", err
	}
	parent, err := resolveRestorePath(filepath.Dir(absolute))
	if err != nil {
		return "", err
	}
	return filepath.Join(parent, filepath.Base(absolute)), nil
}

func isPathInsideDirectory(directory, path string) bool {
	relative, err := filepath.Rel(directory, path)
	return err == nil && filepath.IsLocal(relative)
}

const (
	rootUserID  = 0
	rootGroupID = 0
)

type fileOwner struct {
	userID  int
	groupID int
}

func ownerForEntry(entry archives.FileInfo, spec RestoreSpec) fileOwner {
	if header, ok := entry.Header.(*tar.Header); ok && header.Uid == rootUserID {
		return fileOwner{userID: rootUserID, groupID: rootGroupID}
	}
	return fileOwner{userID: spec.RunnerUID, groupID: spec.RunnerGID}
}

type restoredDirectory struct {
	mode  os.FileMode
	owner fileOwner
}

type restoreDestination struct {
	root *os.Root
	// Original permissions and owners, applied after extraction; "." is the destination root.
	directories map[string]restoredDirectory
}

func openRestoreDestinations(spec RestoreSpec) (map[string]*restoreDestination, error) {
	destinations := make(map[string]*restoreDestination)
	for _, directory := range []struct{ name, path string }{
		{"workspace", spec.WorkspaceDirectory},
		{"sessions", spec.SessionDirectory},
	} {
		destination, err := openRestoreDestination(directory.path)
		if err != nil {
			closeRestoreDestinations(destinations)
			return nil, fmt.Errorf("open %s destination: %w", directory.name, err)
		}
		destinations[directory.name] = destination
	}
	return destinations, nil
}

func closeRestoreDestinations(destinations map[string]*restoreDestination) {
	for _, destination := range destinations {
		_ = destination.root.Close()
	}
}

func openRestoreDestination(path string) (*restoreDestination, error) {
	if err := os.MkdirAll(path, 0700); err != nil {
		return nil, err
	}
	root, err := os.OpenRoot(path)
	if err != nil {
		return nil, err
	}
	return &restoreDestination{root: root, directories: make(map[string]restoredDirectory)}, nil
}

func restoreEntries(ctx context.Context, archive io.Reader, destinations map[string]*restoreDestination, spec RestoreSpec) error {
	// The library calls this once for each file, directory, or symlink in the archive.
	restoreEntry := func(_ context.Context, entry archives.FileInfo) error {
		destination, relativePath, err := destinationForEntry(destinations, entry.NameInArchive)
		if err != nil {
			return err
		}
		return destination.restoreEntry(relativePath, entry, spec)
	}

	extractor := archives.Tar{}
	return extractor.Extract(ctx, archive, restoreEntry)
}

func destinationForEntry(destinations map[string]*restoreDestination, archivePath string) (*restoreDestination, string, error) {
	// Reject absolute paths and parent traversal before choosing a destination.
	pathParts := strings.Split(archivePath, "/")
	if !filepath.IsLocal(archivePath) || slices.Contains(pathParts, "..") {
		return nil, "", fmt.Errorf("checkpoint entry %q must stay inside its destination", archivePath)
	}

	// "workspace/notes/report.md" becomes rootName="workspace", relativePath="notes/report.md".
	archivePath = strings.TrimSuffix(archivePath, "/")
	rootName, relativePath, _ := strings.Cut(archivePath, "/")
	destination, exists := destinations[rootName]
	if !exists {
		return nil, "", fmt.Errorf("unexpected checkpoint root %q", rootName)
	}

	// An entry named "workspace" represents the destination directory itself.
	if relativePath == "" {
		relativePath = "."
	}
	return destination, relativePath, nil
}

func (d *restoreDestination) restoreEntry(relativePath string, entry archives.FileInfo, spec RestoreSpec) error {
	owner := ownerForEntry(entry, spec)
	switch {
	case entry.IsDir():
		// Keep directories writable until all their contents have been restored.
		if err := d.root.MkdirAll(relativePath, 0700); err != nil {
			return err
		}
		d.directories[relativePath] = restoredDirectory{mode: entry.Mode().Perm(), owner: owner}
		return nil
	case entry.Mode()&os.ModeSymlink != 0:
		if err := d.root.Symlink(entry.LinkTarget, relativePath); err != nil {
			return err
		}
		// Change the link owner, without touching its target.
		return d.root.Lchown(relativePath, owner.userID, owner.groupID)
	case entry.Mode().IsRegular() && entry.LinkTarget == "":
		return d.restoreFile(relativePath, entry, owner)
	default:
		return fmt.Errorf("checkpoint entry must be a directory, regular file, or symlink")
	}
}

func (d *restoreDestination) restoreFile(relativePath string, entry archives.FileInfo, owner fileOwner) error {
	input, err := entry.Open()
	if err != nil {
		return err
	}
	defer input.Close()
	output, err := d.root.OpenFile(relativePath, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if err != nil {
		return err
	}
	writeErr := writeFileContentsAndPermissions(output, input, entry.Mode().Perm(), owner)
	return errors.Join(writeErr, output.Close())
}

func writeFileContentsAndPermissions(output *os.File, input io.Reader, mode os.FileMode, owner fileOwner) error {
	if _, err := io.Copy(output, input); err != nil {
		return err
	}
	if err := output.Chown(owner.userID, owner.groupID); err != nil {
		return err
	}
	return output.Chmod(mode)
}

func (d *restoreDestination) applyDirectoryOwnershipAndPermissions() error {
	if _, exists := d.directories["."]; !exists {
		return fmt.Errorf("checkpoint is missing its root directory entry")
	}
	for _, name := range directoryPathsChildrenFirst(d.directories) {
		directory := d.directories[name]
		if err := d.root.Chown(name, directory.owner.userID, directory.owner.groupID); err != nil {
			return err
		}
		if err := d.root.Chmod(name, directory.mode); err != nil {
			return err
		}
	}
	return nil
}

func directoryPathsChildrenFirst(directories map[string]restoredDirectory) []string {
	paths := make([]string, 0, len(directories))
	for path := range directories {
		paths = append(paths, path)
	}
	// A child path is longer than its parent: "docs/examples", "docs", ".".
	// Set restrictive parent permissions last, while children are still accessible.
	slices.SortFunc(paths, func(first, second string) int {
		return cmp.Compare(len(second), len(first))
	})
	return paths
}
