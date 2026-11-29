package strategy

import (
	"github.com/VladAluas/Sisyphus/internal/extractors"
	"github.com/VladAluas/Sisyphus/internal/storage"
	"github.com/VladAluas/Sisyphus/internal/transformers"
)

func NewStrategyRegistry(postgres extractors.Extractor, objects func() (storage.Storage, error)) *StrategyRegistry {
	r := NewRegistry()

	// Bronze dispatches by source type because the ingest path depends on the module.
	brRegistry := extractors.NewExtractorsRegistry(postgres, objects)
	brStrategy := NewBronzeStrategy(brRegistry)

	// Silver has its own registry so transformation can evolve independently of ingestion.
	slRegistry := transformers.NewCleanRegistry()
	slStrategy := NewSilverStrategy(slRegistry)

	r.Register("BRONZE_LAYER", brStrategy)
	r.Register("SILVER_LAYER", slStrategy)

	return r
}
