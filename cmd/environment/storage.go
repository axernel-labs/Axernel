package environment

import (
	"context"
	"fmt"

	"github.com/Stackdome/Axernel-Strands/internal/config"
	"github.com/Stackdome/Axernel-Strands/pkg/storage"
	localstorage "github.com/Stackdome/Axernel-Strands/pkg/storage/local"
	s3storage "github.com/Stackdome/Axernel-Strands/pkg/storage/s3"
	"github.com/aws/aws-sdk-go-v2/aws"
	awsconfig "github.com/aws/aws-sdk-go-v2/config"
	awss3 "github.com/aws/aws-sdk-go-v2/service/s3"
)

func (e *environmentImpl) initializeStorage(ctx context.Context) error {
	var (
		backend storage.StorageBackend
		err     error
	)

	switch e.Config.Storage.Backend {
	case config.StorageBackendLocal:
		backend, err = localstorage.NewStorage(localstorage.StorageSpec{
			Directory: e.Config.Storage.Local.Directory,
		})
	case config.StorageBackendS3:
		backend, err = newS3Storage(ctx, e.Config.Storage.S3)
	default:
		return fmt.Errorf("unsupported storage backend %q", e.Config.Storage.Backend)
	}

	if err != nil {
		return fmt.Errorf("initialize storage: %w", err)
	}

	e.StorageBackend = backend
	return nil
}

func newS3Storage(ctx context.Context, settings config.S3StorageConfig) (storage.StorageBackend, error) {
	awsConfig, err := awsconfig.LoadDefaultConfig(ctx, awsconfig.WithRegion(settings.Region))
	if err != nil {
		return nil, fmt.Errorf("load AWS configuration: %w", err)
	}

	client := awss3.NewFromConfig(awsConfig, func(options *awss3.Options) {
		options.UsePathStyle = settings.ForcePathStyle
		if settings.Endpoint != "" {
			options.BaseEndpoint = aws.String(settings.Endpoint)
		}
	})

	return s3storage.NewStorage(s3storage.StorageSpec{
		Client: client,
		Bucket: settings.Bucket,
	}), nil
}
