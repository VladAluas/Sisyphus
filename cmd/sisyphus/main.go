// Package main is the main entry point for the application
package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"os"
	"sync"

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
	// CLI arguments
	args := os.Args
	cfg, err := config.Load()
	if err != nil {
		log.Fatal(err)
	}

	if len(args) < 2 {
		log.Fatal("batch code missing")
	}
	batchCode := args[1]

	// Database
	pg, err := db.NewDatabase(
		cfg.DBHost,
		cfg.DBPort,
		cfg.DBName,
		cfg.DBUser,
		cfg.DBPass,
	)
	if err != nil {
		log.Fatal(err)
	}

	defer pg.Close()

	// Context
	ctx := context.Background()

	// Worker Pool
	pool := worker.New(2)

	// Repository
	repo := repository.NewRepository(pg)

	// Service
	srv := service.NewBatchService(pg, repo)

	objects := sync.OnceValues(func() (storage.Storage, error) {
		if cfg.MinIOEndpoint == "" || cfg.MinIOAccessKey == "" || cfg.MinIOSecretKey == "" {
			return nil, fmt.Errorf("Bronze modules require MinIO configuration")
		}
		return storage.NewMinioStorage(storage.MinIOConfig{
			Endpoint: cfg.MinIOEndpoint, AccessKey: cfg.MinIOAccessKey,
			SecretKey: cfg.MinIOSecretKey, UseSSL: cfg.MinIOUseSSL,
		})
	})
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
		log.Fatal(err)
	}

	orch := orchestrator.New(pool, stratReg, repo.UpdateModuleStatus)
	runErr := orch.Run(ctx, plan)
	statusErr := srv.UpdateBatchRunStatus(context.WithoutCancel(ctx), plan, runErr)
	if err := errors.Join(runErr, statusErr); err != nil {
		log.Fatal(err)
	}
}
