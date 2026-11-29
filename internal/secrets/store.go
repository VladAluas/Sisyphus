// Package secrets is meant to help with the management of passowords and secrets (Key Vaults)
package secrets

import "context"

type Store interface {
	Get(ctx context.Context, path string) (map[string]string, error)
}
