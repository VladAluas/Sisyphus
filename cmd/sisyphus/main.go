// Package main is the main entry point for the application
package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"os"
	"os/signal"
	"strings"
	"sync"
	"syscall"
	"time"

	"github.com/VladAluas/Sisyphus/internal/config"
	"github.com/VladAluas/Sisyphus/internal/db"
	"github.com/VladAluas/Sisyphus/internal/extractors"
	"github.com/VladAluas/Sisyphus/internal/orchestrator"
	"github.com/VladAluas/Sisyphus/internal/repository"
	"github.com/VladAluas/Sisyphus/internal/secrets"
	"github.com/VladAluas/Sisyphus/internal/service"
	"github.com/VladAluas/Sisyphus/internal/storage"
	"github.com/VladAluas/Sisyphus/internal/strategy"
	"github.com/VladAluas/Sisyphus/internal/worker"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	// Exit from main only after run returns so its deferred cleanup can finish.
	err := run(ctx, os.Args[1:])
	stop()
	if err != nil {
		log.Fatal(err)
	}
}

func run(ctx context.Context, args []string) error {
	// Report invocation errors before reading credentials or opening a database connection.
	if len(args) == 0 || strings.TrimSpace(args[0]) == "" {
		return errors.New("batch code missing")
	}
	batchCode := args[0]

	cfg, err := config.Load()
	if err != nil {
		return fmt.Errorf("load configuration: %w", err)
	}

	pg, err := db.NewDatabase(
		cfg.DBHost,
		cfg.DBPort,
		cfg.DBName,
		cfg.DBUser,
		cfg.DBPass,
	)
	if err != nil {
		return fmt.Errorf("open metadata database: %w", err)
	}
	defer pg.Close()

	// Keep source and storage concurrency bounded while modules in a layer run in parallel.
	pool := worker.New(2)
	repo := repository.NewRepository(pg)
	srv := service.NewBatchService(pg, repo)

	// Bronze workers share one MinIO client, and Silver-only runs can skip its setup.
	objects := sync.OnceValues(func() (storage.Storage, error) {
		if cfg.MinIOEndpoint == "" || cfg.MinIOAccessKey == "" || cfg.MinIOSecretKey == "" {
			return nil, fmt.Errorf("Bronze modules require MinIO configuration")
		}
		return storage.NewMinioStorage(storage.MinIOConfig{
			Endpoint: cfg.MinIOEndpoint, AccessKey: cfg.MinIOAccessKey,
			SecretKey: cfg.MinIOSecretKey, UseSSL: cfg.MinIOUseSSL,
		})
	})
	// Share one AppRole login across PostgreSQL workers. CSV and API sources need no token.
	store := sync.OnceValues(func() (secrets.Store, error) {
		if cfg.OpenBaoAddress == "" || cfg.OpenBaoRoleID == "" || cfg.OpenBaoSecretID == "" {
			return nil, fmt.Errorf("PostgreSQL modules require OpenBao AppRole configuration")
		}
		return secrets.NewOpenBaoStore(ctx, cfg.OpenBaoAddress, cfg.OpenBaoRoleID, cfg.OpenBaoSecretID, cfg.OpenBaoMount)
	})
	postgres := extractors.NewPostgresqlExtractor(store, objects)
	stratReg := strategy.NewStrategyRegistry(postgres, objects)

	plan, err := srv.StartBatchRun(ctx, batchCode)
	if err != nil {
		return fmt.Errorf("start batch %s: %w", batchCode, err)
	}

	// Bound each status write so a stalled metadata connection cannot hold up finalization indefinitely.
	updateModuleStatus := func(ctx context.Context, runID, status string) error {
		statusCtx, cancel := context.WithTimeout(ctx, 3*time.Second)
		defer cancel()
		return repo.UpdateModuleStatus(statusCtx, runID, status)
	}
	orch := orchestrator.New(pool, stratReg, updateModuleStatus)
	runErr := orch.Run(ctx, plan)

	// Allow the final status write to finish after execution has been canceled.
	statusCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
	defer cancel()
	statusErr := srv.UpdateBatchRunStatus(statusCtx, plan, runErr)
	if statusErr != nil {
		statusErr = fmt.Errorf("record final status for batch %s: %w", batchCode, statusErr)
	}
	return errors.Join(runErr, statusErr)
}
