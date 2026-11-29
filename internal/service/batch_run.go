// Package service helps run the repository
package service

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/VladAluas/Sisyphus/internal/domain"
	"github.com/VladAluas/Sisyphus/internal/repository"
)

type BatchService struct {
	db   *sql.DB
	repo *repository.Repository
}

func NewBatchService(db *sql.DB, repo *repository.Repository) *BatchService {
	return &BatchService{db, repo}
}

func (s *BatchService) StartBatchRun(ctx context.Context, batchCode string) (domain.ExecutionPlan, error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return domain.ExecutionPlan{}, err
	}
	defer tx.Rollback()

	// Hold the same lock through the running check and the claim so two invocations cannot both start.
	if _, err := tx.ExecContext(ctx, `SELECT pg_advisory_xact_lock(hashtext($1))`, batchCode); err != nil {
		return domain.ExecutionPlan{}, err
	}

	err = s.repo.CheckRunningInstance(ctx, tx, batchCode)
	if err != nil {
		return domain.ExecutionPlan{}, err
	}

	plan, err := s.repo.FindRerunnableBatches(ctx, tx, batchCode)
	if err != nil {
		return domain.ExecutionPlan{}, err
	}

	configured, err := s.repo.LoadPlan(ctx, tx, batchCode)
	if err != nil {
		return domain.ExecutionPlan{}, err
	}

	// Reuse the prior run IDs so the retry updates the original history and preserves completed work.
	fmt.Printf("Checking for previous failed runs of %s\n", batchCode)
	if plan.Batch.BatchRunID != "" {
		fmt.Printf("There was a failed batch: %s\n", plan.Batch.BatchRunID)
		plan.Layers, err = configureRetry(plan.Layers, configured.Layers)
		if err != nil {
			return domain.ExecutionPlan{}, err
		}
		for _, layer := range plan.Layers {
			for _, module := range layer.Modules {
				if err := s.repo.SetModuleStatus(ctx, tx, module.ModuleRunID, "PENDING"); err != nil {
					return domain.ExecutionPlan{}, err
				}
			}
		}
		if err := s.repo.UpdateBatchStatus(ctx, tx, plan.Batch.BatchRunID, "RUNNING"); err != nil {
			return domain.ExecutionPlan{}, err
		}
		if err := tx.Commit(); err != nil {
			return domain.ExecutionPlan{}, err
		}
		return plan, nil
	} else {
		fmt.Print("No failed Batch found. Continuing...\n")
	}

	// Allocate every run ID before workers start so each module has a status row to update.
	fmt.Printf("%s is not running. Proceeding with new run\n", batchCode)

	executionPlan, err := s.repo.InsertNewRun(ctx, tx, configured)
	if err != nil {
		return domain.ExecutionPlan{}, err
	}

	// Publish the batch claim and its child rows together so workers see a complete run.
	if err = tx.Commit(); err != nil {
		return domain.ExecutionPlan{}, err
	}
	return executionPlan, nil
}

func (s *BatchService) UpdateBatchRunStatus(ctx context.Context, batch domain.ExecutionPlan, runErr error) error {
	b := batch
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	// Roll module outcomes up to layers before deriving the batch status from those layers.
	for _, ly := range b.Layers {
		status, err := s.repo.CheckLayerStatus(ctx, tx, b.Batch.BatchRunID, ly.LayerCode)
		if err != nil {
			return err
		}
		err = s.repo.UpdateLayerStatus(ctx, tx, ly.LayerRunID, status)
		if err != nil {
			return err
		}
	}

	status, err := s.repo.CheckBatchStatus(ctx, tx, b.Batch.BatchRunID)
	if err != nil {
		return err
	}

	// Dispatch and status-write errors can fail a run before any module records FAILED.
	if runErr != nil {
		status = "FAILED"
	}
	err = s.repo.UpdateBatchStatus(ctx, tx, b.Batch.BatchRunID, status)
	if err != nil {
		return err
	}

	if err = tx.Commit(); err != nil {
		return err
	}

	return nil
}

// configureRetry keeps the original run IDs but uses current settings and layer order.
// This lets operators fix source configuration before retrying.
func configureRetry(retry, configured []domain.ExecutionLayer) ([]domain.ExecutionLayer, error) {
	pending := make(map[string]domain.ExecutionLayer, len(retry))
	for _, layer := range retry {
		pending[layer.LayerID] = layer
	}

	var result []domain.ExecutionLayer
	for _, config := range configured {
		layer, exists := pending[config.LayerID]
		if !exists {
			continue
		}
		modules := make(map[string]domain.ExecutionUnit, len(config.Modules))
		for _, module := range config.Modules {
			modules[module.ModuleID] = module
		}
		layer.LayerCode = config.LayerCode
		for i, module := range layer.Modules {
			current, exists := modules[module.ModuleID]
			if !exists {
				return nil, fmt.Errorf("retry module %s is missing from the batch configuration", module.ModuleCode)
			}
			current.ModuleRunID = module.ModuleRunID
			layer.Modules[i] = current
		}
		result = append(result, layer)
		delete(pending, config.LayerID)
	}
	if len(pending) != 0 {
		return nil, fmt.Errorf("retry includes layers missing from the batch configuration")
	}
	return result, nil
}
