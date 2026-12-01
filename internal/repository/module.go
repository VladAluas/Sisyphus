// Package repository manages the metadata connection with the DB
package repository

import (
	"context"

	"github.com/VladAluas/Sisyphus/internal/domain"
)

func (r *Repository) InsertModuleRun(ctx context.Context, db DBTX, batchRunID string, layerRunID string, module domain.ExecutionUnit) (domain.ExecutionUnit, error) {
	// Retain source settings so dispatch can use the same module after its run ID is assigned.
	moduleRun := module
	query := `
	INSERT INTO dp_ctrl.LOG_MODULE_RUN
	(
		 BATCH_RUN_ID
		,LAYER_RUN_ID
		,MODULE_ID
		,STATUS
		,REPROCESS_RUN
		,START_TIME
	)
	VALUES ($1, $2, $3, 'PENDING', 'N', Now())
	RETURNING MODULE_RUN_ID
	`
	err := db.QueryRowContext(ctx, query, batchRunID, layerRunID, module.ModuleID).Scan(&moduleRun.ModuleRunID)
	if err != nil {
		return domain.ExecutionUnit{}, err
	}

	return moduleRun, nil
}

func (r *Repository) UpdateModuleStatus(ctx context.Context, runID string, status string) error {
	return r.SetModuleStatus(ctx, r.db, runID, status)
}

// SetModuleStatus clears an explicit reprocess request only after that module succeeds.
func (r *Repository) SetModuleStatus(ctx context.Context, db DBTX, runID string, status string) error {
	_, err := db.ExecContext(ctx, `
		UPDATE dp_ctrl.LOG_MODULE_RUN
		SET STATUS = $1, REPROCESS_RUN = CASE WHEN $3 THEN 'N' ELSE REPROCESS_RUN END
		WHERE MODULE_RUN_ID = $2
	`, status, runID, status == "SUCCESS")
	return err
}
