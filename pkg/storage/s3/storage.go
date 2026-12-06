package s3

import (
	"context"
	"errors"
	"fmt"
	"io"
	"time"

	"github.com/Stackdome/Axernel-Strands/pkg/storage"
	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/feature/s3/transfermanager"
	awss3 "github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/aws/aws-sdk-go-v2/service/s3/types"
	"github.com/aws/smithy-go"
)

const (
	uploadPartSize       = 8 << 20
	uploadCleanupTimeout = 10 * time.Second
	noExistingObject     = "*"

	errorCodePreconditionFailed = "PreconditionFailed"
	errorCodeNoSuchKey          = "NoSuchKey"
)

type StorageSpec struct {
	Client *awss3.Client
	Bucket string
}

type s3Storage struct {
	client   *awss3.Client
	uploader *transfermanager.Client
	bucket   string
}

func NewStorage(spec StorageSpec) storage.StorageBackend {
	uploader := transfermanager.New(spec.Client, func(options *transfermanager.Options) {
		options.PartSizeBytes = uploadPartSize
		options.MultipartUploadThreshold = uploadPartSize
		options.Concurrency = 1
		options.FailTimeout = uploadCleanupTimeout
		options.RequestChecksumCalculation = aws.RequestChecksumCalculationWhenRequired
	})

	return &s3Storage{
		client:   spec.Client,
		uploader: uploader,
		bucket:   spec.Bucket,
	}
}

func (s *s3Storage) Put(ctx context.Context, key string, content io.Reader) error {
	_, err := s.uploader.UploadObject(ctx, &transfermanager.UploadObjectInput{
		Bucket:      aws.String(s.bucket),
		Key:         aws.String(key),
		Body:        content,
		IfNoneMatch: aws.String(noExistingObject),
	})
	if err != nil {
		return fmt.Errorf("upload object %q: %w", key, classifyStorageError(err))
	}

	return nil
}

func (s *s3Storage) Open(ctx context.Context, key string) (io.ReadCloser, error) {
	response, err := s.client.GetObject(ctx, &awss3.GetObjectInput{
		Bucket: aws.String(s.bucket),
		Key:    aws.String(key),
	})
	if err != nil {
		return nil, fmt.Errorf("open object %q: %w", key, classifyStorageError(err))
	}

	return response.Body, nil
}

func (s *s3Storage) Exists(ctx context.Context, key string) (bool, error) {
	_, err := s.client.HeadObject(ctx, &awss3.HeadObjectInput{
		Bucket: aws.String(s.bucket),
		Key:    aws.String(key),
	})
	if err == nil {
		return true, nil
	}

	var notFound *types.NotFound
	if errors.As(err, &notFound) {
		return false, nil
	}
	return false, fmt.Errorf("inspect object %q: %w", key, err)
}

func (s *s3Storage) Delete(ctx context.Context, key string) error {
	_, err := s.client.DeleteObject(ctx, &awss3.DeleteObjectInput{
		Bucket: aws.String(s.bucket),
		Key:    aws.String(key),
	})
	if err != nil {
		return fmt.Errorf("delete object %q: %w", key, err)
	}

	return nil
}

func classifyStorageError(err error) error {
	var providerError smithy.APIError
	if !errors.As(err, &providerError) {
		return err
	}

	switch providerError.ErrorCode() {
	case errorCodePreconditionFailed:
		return errors.Join(storage.ErrAlreadyExists, err)
	case errorCodeNoSuchKey:
		return errors.Join(storage.ErrNotFound, err)
	default:
		return err
	}
}
