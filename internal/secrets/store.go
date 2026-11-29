// Package secrets lets connectors retrieve credentials without depending on a specific vault.
package secrets

import "context"

type Store interface {
	Get(ctx context.Context, path string) (map[string]string, error)
}
