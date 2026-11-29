// Package storage lets extractors stream objects without depending on a storage vendor’s client.
package storage

import (
	"context"
	"io"
)

type Storage interface {
	// Put accepts -1 for streams whose full size is unavailable before upload.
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
