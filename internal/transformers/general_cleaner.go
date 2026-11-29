package transformers

import (
	"context"
	"fmt"

	"github.com/VladAluas/Sisyphus/internal/domain"
)

// GeneralCleaner is a placeholder that lets the Silver layer participate in orchestration while cleaning is unimplemented.
type GeneralCleaner struct{}

func (p *GeneralCleaner) Clean(ctx context.Context, task domain.ExecutionUnit) error {
	fmt.Printf("GENERAL_CLEANER: Cleaning data for %s\n", task.ModuleCode)

	return nil
}
