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

// DBTX lets the same repository operations participate in a caller transaction or run against the pool.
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

// InsertNewRun attaches persisted IDs before dispatch so each worker can update its own run row.
func (r *Repository) InsertNewRun(ctx context.Context, db DBTX, plan domain.ExecutionPlan) (domain.ExecutionPlan, error) {
	if err := r.InsertBatchRun(ctx, db, &plan.Batch); err != nil {
		return domain.ExecutionPlan{}, err
	}

	for i, layer := range plan.Layers {
		layerRun, err := r.InsertLayerRun(ctx, db, layer, plan.Batch.BatchRunID)
		if err != nil {
			return domain.ExecutionPlan{}, err
		}
		for j, module := range layer.Modules {
			moduleRun, err := r.InsertModuleRun(ctx, db, plan.Batch.BatchRunID, layerRun.LayerRunID, module)
			if err != nil {
				return domain.ExecutionPlan{}, err
			}
			layerRun.Modules[j] = moduleRun
		}
		plan.Layers[i] = layerRun
	}
	return plan, nil
}
