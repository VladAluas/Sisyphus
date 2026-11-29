package storage

import (
	"context"
	"fmt"
	"io"
	"mime"
	"path"

	"github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"
)

type MinIOConfig struct {
	Endpoint  string
	AccessKey string
	SecretKey string
	UseSSL    bool
}

type MinIOStorage struct {
	client *minio.Client
}

func NewMinioStorage(cfg MinIOConfig) (*MinIOStorage, error) {
	client, err := minio.New(
		cfg.Endpoint,
		&minio.Options{
			Creds:  credentials.NewStaticV4(cfg.AccessKey, cfg.SecretKey, ""),
			Secure: cfg.UseSSL,
		},
	)
	if err != nil {
		return nil, fmt.Errorf("create MinIO client: %w", err)
	}

	return &MinIOStorage{
		client: client,
	}, nil
}

func (s *MinIOStorage) Put(ctx context.Context, bucket string, object string, reader io.Reader, size int64) error {
	options := minio.PutObjectOptions{ContentType: mime.TypeByExtension(path.Ext(object))}
	if size < 0 {
		// Override the SDK’s large default multipart buffer to limit memory use per streaming worker.
		options.PartSize = 32 * 1024 * 1024
	}
	_, err := s.client.PutObject(ctx, bucket, object, reader, size, options)
	if err != nil {
		return fmt.Errorf("put object %s/%s: %w", bucket, object, err)
	}

	return nil
}

func (s *MinIOStorage) Get(ctx context.Context, bucket string, object string) (io.ReadCloser, error) {
	result, err := s.client.GetObject(ctx, bucket, object, minio.GetObjectOptions{})
	if err != nil {
		return nil, fmt.Errorf("get object %s/%s: %w", bucket, object, err)
	}

	return result, nil
}

func (s *MinIOStorage) Delete(ctx context.Context, bucket string, object string) error {
	err := s.client.RemoveObject(ctx, bucket, object, minio.RemoveObjectOptions{})
	if err != nil {
		return fmt.Errorf("delete object %s/%s: %w", bucket, object, err)
	}

	return nil
}

func (s *MinIOStorage) Exists(ctx context.Context, bucket string, object string) (bool, error) {
	_, err := s.client.StatObject(ctx, bucket, object, minio.StatObjectOptions{})
	// A missing object is a valid lookup result. Bucket and permission errors still need to surface.
	if minio.ToErrorResponse(err).Code == "NoSuchKey" {
		return false, nil
	}
	if err != nil {
		return false, err
	}

	return true, nil
}
