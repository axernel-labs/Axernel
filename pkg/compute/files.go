package compute

import (
	"context"
	"errors"
	"io"
	"io/fs"
)

var ErrFileUnavailable = errors.New("file is missing or not a regular file")

type FileTransfer interface {
	Upload(ctx context.Context, reference InstanceReference, file UploadFile) error
	Download(
		ctx context.Context,
		reference InstanceReference,
		sourcePath string,
		destination io.Writer,
	) (int64, error)
}

type UploadFile struct {
	DestinationPath string
	Mode            fs.FileMode
	DirectoryMode   fs.FileMode
	Content         io.Reader
}
