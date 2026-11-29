// Package worker bounds module concurrency within an execution layer.
package worker

import (
	"context"

	"github.com/VladAluas/Sisyphus/internal/domain"
)

type Processor interface {
	Process(ctx context.Context, layer domain.ExecutionUnit) error
}
