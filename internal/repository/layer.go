// Package repository manages the metadata connection with the DB
package repository

import (
	"context"

	"github.com/VladAluas/Sisyphus/internal/domain"
)

func (r *Repository) InsertLayerRun(ctx context.Context, db DBTX, layer domain.ExecutionLayer, batchRunID string) (domain.ExecutionLayer, error) {
	layerRunID := layer
	query := `
	INSERT INTO dp_ctrl.LOG_LAYER_RUN
	(
		 BATCH_RUN_ID
		,LAYER_ID
		,STATUS
		,REPROCESS_RUN
		,START_TIME
	)
	VALUES ($1, $2, 'PENDING', 'N', Now())
	RETURNING LAYER_RUN_ID
	`
	err := db.QueryRowContext(ctx, query, batchRunID, layerRunID.LayerID).Scan(&layerRunID.LayerRunID)
	if err != nil {
		return domain.ExecutionLayer{}, err
	}

	return layerRunID, nil
}

func (r *Repository) CheckLayerStatus(ctx context.Context, db DBTX, batchRunID string, layerCode string) (string, error) {
	status := "SUCCESS"
	query := `
	SELECT
		MODULE_RUN_STATUS
	FROM dp_monitor.v_Log_BatchModuleRun
	WHERE 1 = 1
	  AND BATCH_RUN_ID = $1
	  AND LAYER_CODE = $2
	  AND MODULE_RUN_STATUS IN ('FAILED', 'PENDING')
	`
	rows, err := db.QueryContext(ctx, query, batchRunID, layerCode)
	if err != nil {
		return "", err
	}
	defer rows.Close()

	for rows.Next() {
		var moduleStatus string

		err := rows.Scan(&moduleStatus)
		if err != nil {
			return "", err
		}
		// A failure takes precedence over pending work regardless of the order returned by PostgreSQL.
		if moduleStatus == "FAILED" {
			status = "FAILED"
		} else if status == "SUCCESS" {
			status = "PENDING"
		}
	}
	return status, rows.Err()
}

func (r *Repository) UpdateLayerStatus(ctx context.Context, db DBTX, layerRunID string, status string) error {
	query := `
	UPDATE dp_ctrl.LOG_LAYER_RUN
	SET STATUS = $1, REPROCESS_RUN = CASE WHEN $3 THEN 'N' ELSE REPROCESS_RUN END
	WHERE LAYER_RUN_ID = $2
	`

	_, err := db.ExecContext(ctx, query, status, layerRunID, status == "SUCCESS")
	return err
}
