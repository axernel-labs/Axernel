package compute

import "context"

type ImagePreloader interface {
	PreloadImage(ctx context.Context, image string) error
	Close() error
}
