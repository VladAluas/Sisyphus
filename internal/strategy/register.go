package strategy

import (
	"github.com/VladAluas/Sisyphus/internal/extractors"
	"github.com/VladAluas/Sisyphus/internal/storage"
	"github.com/VladAluas/Sisyphus/internal/transformers"
)

func NewStrategyRegistry(postgres extractors.Extractor, objects func() (storage.Storage, error)) *StrategyRegistry {
	r := NewRegistry()

	// BRONZE STRATEGY
	brRegistry := extractors.NewExtractorsRegistry(postgres, objects)
	brStrategy := NewBronzeStrategy(brRegistry)

	// SILVER STRATEGY
	slRegistry := transformers.NewCleanRegistry()
	slStrategy := NewSilverStrategy(slRegistry)

	r.Register("BRONZE_LAYER", brStrategy)
	r.Register("SILVER_LAYER", slStrategy)

	return r
}
