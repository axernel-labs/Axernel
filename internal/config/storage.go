package config

import "fmt"

type StorageBackendType string

const (
	StorageBackendLocal StorageBackendType = "local"
	StorageBackendS3    StorageBackendType = "s3"
)

type StorageConfig struct {
	Backend StorageBackendType
	Local   LocalStorageConfig
	S3      S3StorageConfig
}

type LocalStorageConfig struct {
	Directory string
}

type S3StorageConfig struct {
	Bucket         string
	Region         string
	Endpoint       string
	ForcePathStyle bool
}

func NewStorageConfig() *StorageConfig {
	return &StorageConfig{}
}

func (c *StorageConfig) LoadEnvVariables() {
	if value, found := EnvStorageBackend.Lookup(); found {
		c.Backend = StorageBackendType(value)
	}
	if value, found := EnvStorageLocalDirectory.Lookup(); found {
		c.Local.Directory = value
	}
	if value, found := EnvStorageS3Bucket.Lookup(); found {
		c.S3.Bucket = value
	}
	if value, found := EnvStorageS3Region.Lookup(); found {
		c.S3.Region = value
	}
	if value, found := EnvStorageS3Endpoint.Lookup(); found {
		c.S3.Endpoint = value
	}
	if value, found := EnvStorageS3ForcePathStyle.Lookup(); found {
		c.S3.ForcePathStyle = value
	}
}

func (c *StorageConfig) Validate() error {
	switch c.Backend {
	case StorageBackendLocal:
		return c.Local.Validate()
	case StorageBackendS3:
		return c.S3.Validate()
	default:
		return fmt.Errorf("storage backend must be local or s3")
	}
}

func (c LocalStorageConfig) Validate() error {
	if c.Directory == "" {
		return fmt.Errorf("local storage directory is required")
	}
	return nil
}

func (c S3StorageConfig) Validate() error {
	if c.Bucket == "" {
		return fmt.Errorf("S3 storage bucket is required")
	}
	if c.Region == "" {
		return fmt.Errorf("S3 storage region is required")
	}
	return nil
}
