package compute

import (
	"context"
	"io"
	"io/fs"
)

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
