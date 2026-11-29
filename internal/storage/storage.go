// Package storage is meant to help with the connection between the ETL and the storage solution used
package storage

import (
	"context"
	"io"
)

type Storage interface {
	Put(
		ctx context.Context,
		bucket string,
		object string,
		reader io.Reader,
		size int64,
	) error

	Get(
		ctx context.Context,
		bucket string,
		object string,
	) (io.ReadCloser, error)

	Delete(
		ctx context.Context,
		bucket string,
		object string,
	) error

	Exists(
		ctx context.Context,
		bucket string,
		object string,
	) (bool, error)
}
