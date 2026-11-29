// Package orchestrator manages the tasks for the ETL.
package orchestrator

import (
	"context"
	"errors"
	"fmt"

	"github.com/VladAluas/Sisyphus/internal/domain"
	"github.com/VladAluas/Sisyphus/internal/strategy"
	"github.com/VladAluas/Sisyphus/internal/worker"
)

type Orchestrator struct {
	pool         *worker.Pool
	strategy     *strategy.StrategyRegistry
	updateStatus func(context.Context, string, string) error
}

func New(pool *worker.Pool, strategies *strategy.StrategyRegistry, updateStatus func(context.Context, string, string) error) *Orchestrator {
	return &Orchestrator{pool: pool, strategy: strategies, updateStatus: updateStatus}
}

func (o *Orchestrator) Run(ctx context.Context, plan domain.ExecutionPlan) error {
	// A layer can depend on the artifacts produced by the preceding layer.
	for _, layer := range plan.Layers {
		executor, err := o.strategy.Get(layer.LayerCode)
		if err != nil {
			return err
		}
		err = o.pool.Run(ctx, layer.Modules, func(ctx context.Context, unit domain.ExecutionUnit) error {
			runErr := executor.Execute(ctx, unit)
			status := "SUCCESS"
			if runErr != nil {
				status = "FAILED"
				runErr = fmt.Errorf("module %s: %w", unit.ModuleCode, runErr)
			}
			// Cancellation stops extraction, but the recorded outcome is needed to make the run retryable.
			if err := o.updateStatus(context.WithoutCancel(ctx), unit.ModuleRunID, status); err != nil {
				runErr = errors.Join(runErr, fmt.Errorf("record status for module %s: %w", unit.ModuleCode, err))
			}
			return runErr
		})
		if err != nil {
			return err
		}
	}
	return nil
}
