package checkpoints

import (
	"archive/tar"
	"compress/gzip"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/mholt/archives"
)

type CaptureSpec struct {
	WorkspaceDirectory string
	SessionDirectory   string
	// DestinationPath must be outside both captured directories.
	DestinationPath string
}

type Capturer interface {
	Capture(ctx context.Context, spec CaptureSpec) error
}

type filesystemCapturer struct{}

func NewFilesystemCapturer() Capturer {
	return &filesystemCapturer{}
}

// Capture requires the caller to keep both directories idle throughout capture.
func (c *filesystemCapturer) Capture(ctx context.Context, spec CaptureSpec) (captureErr error) {
	files, err := checkpointFiles(ctx, spec)
	if err != nil {
		return err
	}
	output, err := createTemporaryCheckpoint(spec.DestinationPath)
	if err != nil {
		return err
	}
	defer func() {
		if captureErr != nil {
			captureErr = errors.Join(captureErr, os.Remove(output.Name()))
		}
	}()

	archiveErr := writeArchive(ctx, output, files)
	if err := errors.Join(archiveErr, output.Close()); err != nil {
		return fmt.Errorf("write checkpoint: %w", err)
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	if err := os.Rename(output.Name(), spec.DestinationPath); err != nil {
		return fmt.Errorf("publish checkpoint: %w", err)
	}
	return nil
}

func checkpointFiles(ctx context.Context, spec CaptureSpec) ([]archives.FileInfo, error) {
	var files []archives.FileInfo

	type source struct {
		directory   string
		archiveRoot string
	}
	for _, src := range []source{
		{directory: spec.WorkspaceDirectory, archiveRoot: "workspace"},
		{directory: spec.SessionDirectory, archiveRoot: "sessions"},
	} {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		info, err := os.Lstat(src.directory)
		if err != nil {
			return nil, fmt.Errorf("inspect %s directory: %w", src.archiveRoot, err)
		}
		if !info.IsDir() {
			return nil, fmt.Errorf("%s source must be a directory", src.archiveRoot)
		}
		entries, err := archives.FilesFromDisk(ctx,
			&archives.FromDiskOptions{
				FollowSymlinks: false,
			},
			map[string]string{src.directory: src.archiveRoot},
		)
		if err != nil {
			return nil, fmt.Errorf("list %s files: %w", src.archiveRoot, err)
		}
		for _, entry := range entries {
			if canRestore(entry.Mode()) {
				files = append(files, entry)
			}
		}
	}
	return files, nil
}

// Sockets, pipes and devices can't be restored, so leave them out.
func canRestore(mode os.FileMode) bool {
	return mode.IsRegular() || mode.IsDir() || mode&os.ModeSymlink != 0
}

func createTemporaryCheckpoint(destinationPath string) (*os.File, error) {
	directory := filepath.Dir(destinationPath)
	if err := os.MkdirAll(directory, 0700); err != nil {
		return nil, fmt.Errorf("create checkpoint directory: %w", err)
	}
	file, err := os.CreateTemp(directory, ".checkpoint-*.tar.gz")
	if err != nil {
		return nil, fmt.Errorf("create temporary checkpoint: %w", err)
	}
	return file, nil
}

func writeArchive(ctx context.Context, output io.Writer, files []archives.FileInfo) (archiveErr error) {
	compressed := gzip.NewWriter(output)
	archive := tar.NewWriter(compressed)
	// Close in order and check both errors before publishing the file.
	defer func() {
		archiveErr = errors.Join(archiveErr, archive.Close(), compressed.Close())
	}()
	for _, file := range files {
		if err := ctx.Err(); err != nil {
			return err
		}
		if err := writeArchiveEntry(archive, file); err != nil {
			return fmt.Errorf("archive %q: %w", file.NameInArchive, err)
		}
	}
	return nil
}

func writeArchiveEntry(archive *tar.Writer, file archives.FileInfo) error {
	header, err := tar.FileInfoHeader(file.FileInfo, file.LinkTarget)
	if err != nil {
		return err
	}
	header.Name = file.NameInArchive
	if err := archive.WriteHeader(header); err != nil {
		return err
	}
	if !file.Mode().IsRegular() {
		return nil
	}
	input, err := file.Open()
	if err != nil {
		return err
	}
	_, copyErr := io.Copy(archive, input)
	return errors.Join(copyErr, input.Close())
}
