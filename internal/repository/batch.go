// Package repository manages the metadata connection with the DB
package repository

import (
	"context"
	"fmt"

	"github.com/VladAluas/Sisyphus/internal/domain"
)

// CheckRunningInstance guards against overlapping executions and conflicting writes to the batch outputs.
func (r *Repository) CheckRunningInstance(ctx context.Context, db DBTX, batchCode string) error {
	query := `
		SELECT BATCH_CODE
		FROM dp_ctrl.LOG_BATCH_RUN       lbr
		LEFT JOIN dp_ctrl.LOG_LAYER_RUN  llr ON llr.BATCH_RUN_ID = lbr.BATCH_RUN_ID
		LEFT JOIN dp_ctrl.LOG_MODULE_RUN lmr ON lmr.BATCH_RUN_ID = lbr.BATCH_RUN_ID
		LEFT JOIN dp_ctrl.BATCH            b ON b.BATCH_ID       = lbr.BATCH_ID
		LEFT JOIN dp_ctrl.LAYER            l ON l.LAYER_ID       = llr.LAYER_ID
		LEFT JOIN dp_ctrl.MODULE           m ON m.MODULE_ID      = lmr.MODULE_ID
		WHERE 1 = 1
			AND b.BATCH_CODE = $1
			AND (lbr.STATUS = 'RUNNING'
				OR llr.STATUS = 'RUNNING'
				OR lmr.STATUS = 'RUNNING'
					)
	`

	rows, err := db.QueryContext(ctx, query, batchCode)
	if err != nil {
		return err
	}
	defer rows.Close()

	for rows.Next() {
		var b domain.ExecutionPlan

		err := rows.Scan(&b.Batch.BatchCode)
		if err != nil {
			return err
		}
		if b.Batch.BatchCode != "" {
			return fmt.Errorf("%s is still running, retry later", b.Batch.BatchCode)
		}
	}
	return rows.Err()
}

// FindRerunnableBatches retains run IDs for failed, unfinished, or manually flagged work
// so the retry updates the same execution history.
func (r *Repository) FindRerunnableBatches(ctx context.Context, db DBTX, batchCode string) (domain.ExecutionPlan, error) {
	var plan domain.ExecutionPlan
	var initialized bool

	// Select one historical run so a retry cannot combine module records from separate attempts.
	query := `
	WITH T AS
	(SELECT
		 lbr.BATCH_ID
		,b.BATCH_CODE
		,lbr.BATCH_RUN_ID
		,llr.LAYER_ID
		,l.LAYER_CODE
		,llr.LAYER_RUN_ID
		,lmr.MODULE_ID
		,m.MODULE_CODE
		,lmr.MODULE_RUN_ID
		,lbr.START_TIME
	FROM dp_ctrl.LOG_BATCH_RUN       lbr
	LEFT JOIN dp_ctrl.LOG_LAYER_RUN  llr ON llr.BATCH_RUN_ID = lbr.BATCH_RUN_ID
	LEFT JOIN dp_ctrl.LOG_MODULE_RUN lmr ON lmr.BATCH_RUN_ID = lbr.BATCH_RUN_ID AND lmr.LAYER_RUN_ID = llr.LAYER_RUN_ID
	LEFT JOIN dp_ctrl.BATCH            b ON b.BATCH_ID       = lbr.BATCH_ID
	LEFT JOIN dp_ctrl.LAYER            l ON l.LAYER_ID       = llr.LAYER_ID
	LEFT JOIN dp_ctrl.MODULE           m ON m.MODULE_ID      = lmr.MODULE_ID
	WHERE 1 = 1
		AND b.BATCH_CODE = $1
		AND (lmr.STATUS        = 'FAILED'
			OR (lbr.STATUS = 'FAILED' AND lmr.STATUS = 'PENDING')
			OR lbr.REPROCESS_RUN = 'Y'
			OR llr.REPROCESS_RUN = 'Y'
			OR lmr.REPROCESS_RUN = 'Y'
				)
	)
	SELECT
		 BATCH_ID
		,BATCH_CODE
		,BATCH_RUN_ID
		,LAYER_ID
		,LAYER_CODE
		,LAYER_RUN_ID
		,MODULE_ID
		,MODULE_CODE
		,MODULE_RUN_ID
 FROM T
 WHERE BATCH_RUN_ID = (SELECT BATCH_RUN_ID FROM T ORDER BY START_TIME, BATCH_RUN_ID LIMIT 1)
	`

	rows, err := db.QueryContext(ctx, query, batchCode)
	if err != nil {
		return domain.ExecutionPlan{}, err
	}
	defer rows.Close()

	for rows.Next() {

		var (
			batchID    string
			batchCode  string
			batchRunID string

			layerID    string
			layerCode  string
			layerRunID string

			moduleID    string
			moduleCode  string
			moduleRunID string
		)

		err := rows.Scan(
			&batchID,
			&batchCode,
			&batchRunID,
			&layerID,
			&layerCode,
			&layerRunID,
			&moduleID,
			&moduleCode,
			&moduleRunID,
		)
		if err != nil {
			return domain.ExecutionPlan{}, err
		}

		// The joined rows repeat the batch identity for each child.
		if !initialized {
			plan.Batch = domain.ExecutionBatch{
				BatchID:    batchID,
				BatchCode:  batchCode,
				BatchRunID: batchRunID,
			}

			initialized = true
		}

		// Several selected modules can share the same layer run.
		layerIndex := -1

		for i := range plan.Layers {
			if plan.Layers[i].LayerID == layerID {
				layerIndex = i
				break
			}
		}

		// Keep one entry for each layer so its modules can be dispatched together.
		if layerIndex == -1 {

			plan.Layers = append(
				plan.Layers,
				domain.ExecutionLayer{
					LayerID:    layerID,
					LayerCode:  layerCode,
					LayerRunID: layerRunID,
				},
			)

			layerIndex = len(plan.Layers) - 1
		}

		// The outer joins can return a layer without a module.
		if moduleID != "" {
			plan.Layers[layerIndex].Modules = append(
				plan.Layers[layerIndex].Modules,
				domain.ExecutionUnit{
					ModuleID:    moduleID,
					ModuleCode:  moduleCode,
					ModuleRunID: moduleRunID,
				},
			)
		}
	}

	if err := rows.Err(); err != nil {
		return domain.ExecutionPlan{}, err
	}
	if !initialized {
		return domain.ExecutionPlan{}, err
	}
	return plan, nil
}

// InsertBatchRun assigns the ID that ties layer and module records to this attempt.
func (r *Repository) InsertBatchRun(ctx context.Context, db DBTX, batch *domain.ExecutionBatch) error {
	return db.QueryRowContext(ctx, `
		INSERT INTO dp_ctrl.LOG_BATCH_RUN (BATCH_ID, STATUS, REPROCESS_RUN, START_TIME)
		VALUES ($1, 'RUNNING', 'N', Now())
		RETURNING BATCH_RUN_ID
	`, batch.BatchID).Scan(&batch.BatchRunID)
}

func (r *Repository) CheckBatchStatus(ctx context.Context, db DBTX, batchRunID string) (string, error) {
	status := "SUCCESS"
	query := `
	SELECT 
		LAYER_CODE
	FROM dp_monitor.v_Log_BatchModuleRun
	WHERE 1 = 1
	  AND BATCH_RUN_ID = $1
	  AND LAYER_RUN_STATUS IN ('FAILED', 'PENDING')
	`
	rows, err := db.QueryContext(ctx, query, batchRunID)
	if err != nil {
		return "", err
	}
	defer rows.Close()

	if rows.Next() {
		var ly domain.ExecutionLayer

		err := rows.Scan(&ly.LayerCode)
		if err != nil {
			return "", err
		}
		if ly.LayerCode != "" {
			status = "FAILED"
		}
	}
	return status, rows.Err()
}

func (r *Repository) UpdateBatchStatus(ctx context.Context, db DBTX, batchRunID string, status string) error {
	query := `
	UPDATE dp_ctrl.LOG_BATCH_RUN
	SET STATUS = $1, REPROCESS_RUN = CASE WHEN $3 THEN 'N' ELSE REPROCESS_RUN END
	WHERE BATCH_RUN_ID = $2
	`
	_, err := db.ExecContext(ctx, query, status, batchRunID, status == "SUCCESS")
	return err
}
