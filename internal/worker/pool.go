package worker

import (
	"context"
	"errors"
	"sync"

	"github.com/VladAluas/Sisyphus/internal/domain"
)

type Pool struct {
	workers int
}

func New(workers int) *Pool {
	return &Pool{workers}
}

func (p *Pool) Run(ctx context.Context, units []domain.ExecutionUnit, execute func(context.Context, domain.ExecutionUnit) error) error {
	// An unbuffered queue avoids accumulating work ahead of the available workers.
	jobs := make(chan domain.ExecutionUnit)
	errs := make(chan error)

	var wg sync.WaitGroup

	for range p.workers {

		wg.Add(1)

		go func() {
			defer wg.Done()

			for {
				select {
				case <-ctx.Done():
					return

				case unit, ok := <-jobs:
					if !ok {
						return
					}

					err := execute(ctx, unit)
					errs <- err
				}
			}
		}()
	}

	go func() {
		defer close(jobs)

		for _, unit := range units {
			select {
			case <-ctx.Done():
				return

			case jobs <- unit:
			}
		}
	}()

	go func() {
		wg.Wait()
		close(errs)
	}()

	// Drain every worker result even after an error so workers can finish and the layer can close.
	var runErr error
	for err := range errs {
		if err != nil {
			runErr = errors.Join(runErr, err)
		}
	}

	return errors.Join(runErr, ctx.Err())
}
