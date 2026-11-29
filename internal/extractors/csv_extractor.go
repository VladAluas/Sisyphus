package extractors

import (
	"context"
	"fmt"
	"os"

	"github.com/VladAluas/Sisyphus/internal/domain"
	"github.com/VladAluas/Sisyphus/internal/storage"
)

type CsvExtractor struct {
	objects func() (storage.Storage, error)
}

func (p *CsvExtractor) Extract(ctx context.Context, task domain.ExecutionUnit) error {
	if task.CSVPath == "" || task.MinIOBucket == "" {
		return fmt.Errorf("module %s requires a CSV path and MinIO bucket", task.ModuleCode)
	}
	file, err := os.Open(task.CSVPath)
	if err != nil {
		return fmt.Errorf("open source CSV: %w", err)
	}
	defer file.Close()

	// Use the opened file’s size to give storage an exact upload length.
	info, err := file.Stat()
	if err != nil {
		return fmt.Errorf("stat source CSV: %w", err)
	}
	if !info.Mode().IsRegular() {
		return fmt.Errorf("CSV source %q must be a regular file", task.CSVPath)
	}

	objects, err := p.objects()
	if err != nil {
		return err
	}
	// Bronze keeps the source CSV intact so parsing and cleaning can happen downstream.
	return objects.Put(ctx, task.MinIOBucket, task.ObjectKey(".csv"), file, info.Size())
}
