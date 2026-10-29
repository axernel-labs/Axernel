package local

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/Stackdome/Axernel-Strands/pkg/storage"
	"github.com/google/uuid"
)

type StorageSpec struct {
	Directory string
}

type localStorage struct {
	directory string
}

func NewStorage(spec StorageSpec) (storage.StorageBackend, error) {
	if spec.Directory == "" {
		return nil, fmt.Errorf("storage directory is required")
	}

	directory, err := filepath.Abs(spec.Directory)
	if err != nil {
		return nil, fmt.Errorf("resolve storage directory: %w", err)
	}
	if err := os.MkdirAll(directory, 0700); err != nil {
		return nil, fmt.Errorf("create storage directory: %w", err)
	}

	return &localStorage{directory: directory}, nil
}

func (s *localStorage) Put(ctx context.Context, key string, content io.Reader) error {
	if err := validateKey(key); err != nil {
		return err
	}
	if err := ctx.Err(); err != nil {
		return err
	}

	root, err := os.OpenRoot(s.directory)
	if err != nil {
		return fmt.Errorf("open storage directory: %w", err)
	}
	defer func() { _ = root.Close() }()

	if err := root.MkdirAll(filepath.Dir(key), 0700); err != nil {
		return fmt.Errorf("create object directory: %w", err)
	}

	temporaryPath := key + ".upload-" + uuid.NewString()
	defer func() { _ = root.Remove(temporaryPath) }()

	if err := writeTemporaryFile(ctx, root, temporaryPath, content); err != nil {
		return fmt.Errorf("write object %q: %w", key, err)
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	if err := publishFile(root, temporaryPath, key); err != nil {
		return fmt.Errorf("publish object %q: %w", key, err)
	}

	return nil
}

func writeTemporaryFile(ctx context.Context, root *os.Root, path string, content io.Reader) error {
	file, err := root.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if err != nil {
		return err
	}
	defer func() { _ = file.Close() }()

	reader := &contextReader{ctx: ctx, reader: content}
	if _, err := io.Copy(file, reader); err != nil {
		return err
	}
	if err := file.Sync(); err != nil {
		return err
	}

	return file.Close()
}

func publishFile(root *os.Root, temporaryPath, key string) error {
	if err := root.Link(temporaryPath, key); err != nil {
		if errors.Is(err, os.ErrExist) {
			return errors.Join(storage.ErrAlreadyExists, err)
		}
		return err
	}

	directory, err := root.Open(filepath.Dir(key))
	if err != nil {
		return err
	}
	defer func() { _ = directory.Close() }()

	return directory.Sync()
}

func (s *localStorage) Open(ctx context.Context, key string) (io.ReadCloser, error) {
	if err := validateKey(key); err != nil {
		return nil, err
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	root, err := os.OpenRoot(s.directory)
	if err != nil {
		return nil, fmt.Errorf("open storage directory: %w", err)
	}
	defer func() { _ = root.Close() }()

	file, err := root.Open(key)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			err = errors.Join(storage.ErrNotFound, err)
		}
		return nil, fmt.Errorf("open object %q: %w", key, err)
	}

	return file, nil
}

func (s *localStorage) Exists(ctx context.Context, key string) (bool, error) {
	if err := validateKey(key); err != nil {
		return false, err
	}
	if err := ctx.Err(); err != nil {
		return false, err
	}

	root, err := os.OpenRoot(s.directory)
	if err != nil {
		return false, fmt.Errorf("open storage directory: %w", err)
	}
	defer func() { _ = root.Close() }()

	_, err = root.Stat(key)
	switch {
	case errors.Is(err, os.ErrNotExist):
		return false, nil
	case err != nil:
		return false, fmt.Errorf("inspect object %q: %w", key, err)
	default:
		return true, nil
	}
}

func (s *localStorage) Delete(ctx context.Context, key string) error {
	if err := validateKey(key); err != nil {
		return err
	}
	if err := ctx.Err(); err != nil {
		return err
	}

	root, err := os.OpenRoot(s.directory)
	if err != nil {
		return fmt.Errorf("open storage directory: %w", err)
	}
	defer func() { _ = root.Close() }()

	if err := root.Remove(key); err != nil && !errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("delete object %q: %w", key, err)
	}
	return nil
}

func validateKey(key string) error {
	if key == "." || !filepath.IsLocal(key) {
		return fmt.Errorf("storage key must identify a file beneath the storage directory")
	}
	return nil
}

type contextReader struct {
	ctx    context.Context
	reader io.Reader
}

func (r *contextReader) Read(buffer []byte) (int, error) {
	if err := r.ctx.Err(); err != nil {
		return 0, err
	}
	return r.reader.Read(buffer)
}
