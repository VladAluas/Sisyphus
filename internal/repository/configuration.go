package repository

import (
	"context"
	"fmt"

	"github.com/VladAluas/Sisyphus/internal/domain"
)

func (r *Repository) LoadPlan(ctx context.Context, db DBTX, batchCode string) (domain.ExecutionPlan, error) {
	// Support flattened columns and Aedile’s module parameter map without a view migration.
	rows, err := db.QueryContext(ctx, `
		SELECT cfg.BATCH_ID, cfg.MODULE_LAYER_ID, cfg.MODULE_LAYER_CODE, MIN(cfg.PRIORITY),
		       cfg.MODULE_ID, cfg.MODULE_CODE,
		       COALESCE(NULLIF(cfg.data->>'module_source_system', ''), NULLIF(cfg.data->'module_parameters'->>'module_source_system', ''), 'CSV'),
		       COALESCE(NULLIF(cfg.data->>'postgres_secret_path', ''), cfg.data->'module_parameters'->>'postgres_secret_path', ''),
		       COALESCE(NULLIF(cfg.data->>'postgres_query', ''), cfg.data->'module_parameters'->>'postgres_query', ''),
		       COALESCE(NULLIF(cfg.data->>'minio_bucket', ''), cfg.data->'module_parameters'->>'minio_bucket', ''),
		       COALESCE(NULLIF(cfg.data->>'source_path', ''), cfg.data->'module_parameters'->>'source_path', ''),
		       COALESCE(NULLIF(cfg.data->>'api_url', ''), cfg.data->'module_parameters'->>'api_url', ''),
		       COALESCE(NULLIF(cfg.data->>'target_path', ''), cfg.data->'module_parameters'->>'target_path', '')
		FROM (
			SELECT v.*, to_jsonb(v) AS data
			FROM dp_monitor.v_Config_BatchModuleParameters v
			WHERE v.BATCH_CODE = $1
		) cfg
		GROUP BY 1, 2, 3, 5, 6, 7, 8, 9, 10, 11, 12, 13
		ORDER BY 4, 2, 5
	`, batchCode)
	if err != nil {
		return domain.ExecutionPlan{}, err
	}
	defer rows.Close()

	plan := domain.ExecutionPlan{Batch: domain.ExecutionBatch{BatchCode: batchCode}}
	layerIndexes := make(map[string]int)
	type moduleKey struct{ layerID, moduleID string }
	seen := make(map[moduleKey]bool)
	for rows.Next() {
		var layer domain.ExecutionLayer
		var module domain.ExecutionUnit
		var batchID string
		var priority any
		source := &module.PostgreSQL
		if err := rows.Scan(&batchID, &layer.LayerID, &layer.LayerCode, &priority,
			&module.ModuleID, &module.ModuleCode, &module.ModuleSourceSystem,
			&source.SecretPath, &source.Query, &module.MinIOBucket, &module.SourcePath, &module.APIURL, &module.TargetPath); err != nil {
			return domain.ExecutionPlan{}, err
		}
		if plan.Batch.BatchID != "" && plan.Batch.BatchID != batchID {
			return domain.ExecutionPlan{}, fmt.Errorf("multiple batch IDs configured for %s", batchCode)
		}
		plan.Batch.BatchID = batchID
		key := moduleKey{layer.LayerID, module.ModuleID}
		// Conflicting rows would leave the worker with an ambiguous source or destination.
		if seen[key] {
			return domain.ExecutionPlan{}, fmt.Errorf("multiple configurations for module %s in layer %s", module.ModuleCode, layer.LayerCode)
		}
		seen[key] = true
		// Preserve SQL priority order while folding module rows into their layers.
		index, found := layerIndexes[layer.LayerID]
		if !found {
			index = len(plan.Layers)
			layerIndexes[layer.LayerID] = index
			plan.Layers = append(plan.Layers, layer)
		}
		plan.Layers[index].Modules = append(plan.Layers[index].Modules, module)
	}
	if err := rows.Err(); err != nil {
		return domain.ExecutionPlan{}, err
	}
	if len(plan.Layers) == 0 {
		return domain.ExecutionPlan{}, fmt.Errorf("no modules configured for batch %s", batchCode)
	}
	return plan, nil
}
