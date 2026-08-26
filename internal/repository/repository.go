// Package repository manages the metadata connection with the DB
package repository

import (
	"context"
	"database/sql"

	"github.com/VladAluas/Sisyphus/internal/domain"
)

type Repository struct {
	db *sql.DB
}

func NewRepository(db *sql.DB) *Repository {
	return &Repository{db}
}

type DBTX interface {
	ExecContext(
		ctx context.Context,
		query string,
		args ...any,
	) (sql.Result, error)

	QueryContext(
		ctx context.Context,
		query string,
		args ...any,
	) (*sql.Rows, error)

	QueryRowContext(
		ctx context.Context,
		query string,
		args ...any,
	) *sql.Row
}

func (r *Repository) InsertNewRun(ctx context.Context, db DBTX, batchCode string) (domain.ExecutionPlan, error) {
	executionPlan, err := r.InsertBatchRun(ctx, db, batchCode)
	if err != nil {
		return domain.ExecutionPlan{}, err
	}

	// Insert the layers for the new batch
	layers, err := r.FindLayers(ctx, db, batchCode)
	if err != nil {
		return domain.ExecutionPlan{}, err
	}

	var layerRuns []domain.ExecutionLayer

	for _, layer := range layers {
		var layerRun domain.ExecutionLayer
		layerRun, err := r.InsertLayerRun(ctx, db, layer, executionPlan.Batch.BatchRunID)
		if err != nil {
			return domain.ExecutionPlan{}, err
		}

		// Insert the Modules for each Layer
		modules, err := r.FindModules(ctx, db, executionPlan.Batch.BatchCode, layerRun)
		if err != nil {
			return domain.ExecutionPlan{}, err
		}

		var moduleRuns []domain.ExecutionUnit
		for _, module := range modules {
			module, err := r.InsertModuleRun(ctx, db, executionPlan.Batch.BatchRunID, layerRun.LayerRunID, module)
			if err != nil {
				return domain.ExecutionPlan{}, err
			}
			moduleRuns = append(moduleRuns, module)
		}
		layerRun.Modules = moduleRuns
		layerRuns = append(layerRuns, layerRun)
	}

	executionPlan.Layers = layerRuns

	return executionPlan, nil
}
