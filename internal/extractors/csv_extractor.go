package extractors

import (
	"bytes"
	"context"
	"encoding/csv"
	"fmt"
	"net/url"
	"strings"

	"github.com/VladAluas/Sisyphus/internal/domain"
	"github.com/VladAluas/Sisyphus/internal/storage"
)

type CsvExtractor struct {
	objects func() (storage.Storage, error)
}

func (p *CsvExtractor) Extract(ctx context.Context, task domain.ExecutionUnit) error {
	if task.MinIOBucket == "" {
		return fmt.Errorf("module %s requires a MinIO bucket", task.ModuleCode)
	}

	key := url.PathEscape(task.ModuleCode) + ".csv"
	// S3 paths are key prefixes. Preserve the configured segments when appending the filename.
	if prefix := strings.Trim(task.TargetPath, "/"); prefix != "" {
		key = prefix + "/" + key
	}

	// Record the source path for the smoke test so the module can run before its source is available.
	var payload bytes.Buffer
	writer := csv.NewWriter(&payload)
	if err := writer.WriteAll([][]string{
		{"module_name", "source_path", "minio_bucket", "target_path"},
		{task.ModuleCode, task.SourcePath, task.MinIOBucket, task.TargetPath},
	}); err != nil {
		return fmt.Errorf("encode test CSV: %w", err)
	}

	objects, err := p.objects()
	if err != nil {
		return err
	}
	return objects.Put(ctx, task.MinIOBucket, key, &payload, int64(payload.Len()))
}
