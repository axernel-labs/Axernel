package storage

import (
	"context"
	"errors"
	"io"
)

var (
	ErrNotFound      = errors.New("stored content not found")
	ErrAlreadyExists = errors.New("stored content already exists")
)

type StorageBackend interface {
	Put(ctx context.Context, key string, content io.Reader) error
	Open(ctx context.Context, key string) (io.ReadCloser, error)
	Delete(ctx context.Context, key string) error
}
