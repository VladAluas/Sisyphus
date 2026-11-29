package extractors

import (
	"context"
	"fmt"
	"net/http"

	"github.com/VladAluas/Sisyphus/internal/domain"
	"github.com/VladAluas/Sisyphus/internal/storage"
)

type APIExtractor struct {
	client  *http.Client
	objects func() (storage.Storage, error)
}

func (p *APIExtractor) Extract(ctx context.Context, task domain.ExecutionUnit) error {
	if task.APIURL == "" || task.MinIOBucket == "" {
		return fmt.Errorf("module %s requires an API URL and MinIO bucket", task.ModuleCode)
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, task.APIURL, nil)
	if err != nil {
		return fmt.Errorf("create source API request: %w", err)
	}
	if (req.URL.Scheme != "http" && req.URL.Scheme != "https") || req.URL.Host == "" || req.URL.User != nil {
		return fmt.Errorf("API source must be an HTTP or HTTPS URL without embedded credentials")
	}
	req.Header.Set("Accept", "application/json")

	objects, err := p.objects()
	if err != nil {
		return err
	}
	resp, err := p.client.Do(req)
	if err != nil {
		return fmt.Errorf("request source API: %w", err)
	}
	defer resp.Body.Close()
	// Reject error responses so downstream modules receive only successful source payloads.
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("source API returned HTTP %d", resp.StatusCode)
	}
	// Bronze preserves the source payload, and streaming avoids reading the whole response into memory.
	return objects.Put(ctx, task.MinIOBucket, task.ObjectKey(".json"), resp.Body, resp.ContentLength)
}
