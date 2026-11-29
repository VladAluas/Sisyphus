package extractors

import (
	"net/http"
	"time"

	"github.com/VladAluas/Sisyphus/internal/storage"
)

func NewExtractorsRegistry(postgres Extractor, objects func() (storage.Storage, error)) *ExtractorsRegistry {
	r := NewRegistry()

	r.Register("Postgresql", postgres)
	r.Register("CSV", &CsvExtractor{objects: objects})
	// Bound the complete HTTP exchange so a stalled API cannot occupy a worker indefinitely.
	r.Register("API", &APIExtractor{client: &http.Client{Timeout: 2 * time.Minute}, objects: objects})

	return r
}
