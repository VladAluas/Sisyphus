package extractors

import (
	"context"

	"github.com/VladAluas/Sisyphus/internal/domain"
)

// Extractor gives Bronze a common dispatch boundary for sources with different connection and read behavior.
type Extractor interface {
	Extract(ctx context.Context, unit domain.ExecutionUnit) error
}
