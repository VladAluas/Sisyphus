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

	// Serialize the running check and run claim across CLI invocations.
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

	// Check for failed Batches from previous runs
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

	// If there is no batch running at the time, create a new batchRun
	fmt.Printf("%s is not running. Proceeding with new run\n", batchCode)

	executionPlan, err := s.repo.InsertNewRun(ctx, tx, configured)
	if err != nil {
		return domain.ExecutionPlan{}, err
	}

	// COMMIT transactions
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
