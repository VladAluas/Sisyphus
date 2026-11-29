package extractors

import (
	"context"
	"errors"
	"fmt"
	"io"
	"strings"

	"github.com/VladAluas/Sisyphus/internal/domain"
	"github.com/VladAluas/Sisyphus/internal/secrets"
	"github.com/VladAluas/Sisyphus/internal/storage"
	"github.com/jackc/pgx/v5"
)

type PostgresqlExtractor struct {
	store   func() (secrets.Store, error)
	objects func() (storage.Storage, error)
}

func NewPostgresqlExtractor(store func() (secrets.Store, error), objects func() (storage.Storage, error)) *PostgresqlExtractor {
	return &PostgresqlExtractor{store: store, objects: objects}
}

func (p *PostgresqlExtractor) Extract(ctx context.Context, task domain.ExecutionUnit) error {
	source := task.PostgreSQL
	// Metadata may contain a standalone SQL statement. Drop its terminator before embedding it in COPY.
	query := strings.TrimSuffix(strings.TrimSpace(source.Query), ";")
	if source.SecretPath == "" || query == "" || task.MinIOBucket == "" {
		return fmt.Errorf("module %s requires a PostgreSQL secret path, query, and MinIO bucket", task.ModuleCode)
	}

	objects, err := p.objects()
	if err != nil {
		return err
	}
	store, err := p.store()
	if err != nil {
		return err
	}
	// Execution metadata holds only the secret reference so the plan need not carry database credentials.
	credentials, err := store.Get(ctx, source.SecretPath)
	if err != nil {
		return fmt.Errorf("read source credentials: %w", err)
	}
	for _, field := range []string{"host", "port", "dbname", "username", "password"} {
		if credentials[field] == "" {
			return fmt.Errorf("PostgreSQL secret %q is missing %s", source.SecretPath, field)
		}
	}

	// Quote connection parameters so passwords and other values can contain spaces and quotes.
	quote := strings.NewReplacer("\\", "\\\\", "'", "\\'")
	// Verify the source identity by default while allowing its secret to specify the deployment’s TLS policy.
	sslmode := credentials["sslmode"]
	if sslmode == "" {
		sslmode = "verify-full"
	}
	dsn := fmt.Sprintf("host='%s' port='%s' dbname='%s' user='%s' password='%s' sslmode='%s' default_transaction_read_only=on",
		quote.Replace(credentials["host"]), quote.Replace(credentials["port"]),
		quote.Replace(credentials["dbname"]), quote.Replace(credentials["username"]),
		quote.Replace(credentials["password"]), quote.Replace(sslmode))
	cfg, err := pgx.ParseConfig(dsn)
	if err != nil {
		// A parser diagnostic can include the DSN and its password.
		return errors.New("invalid source PostgreSQL connection configuration")
	}
	conn, err := pgx.ConnectConfig(ctx, cfg)
	if err != nil {
		return fmt.Errorf("connect to source PostgreSQL: %w", err)
	}
	defer conn.Close(context.WithoutCancel(ctx))

	// The pipe lets PostgreSQL and MinIO exchange rows without holding the result set in memory.
	copyCtx, cancelCopy := context.WithCancel(ctx)
	defer cancelCopy()
	reader, writer := io.Pipe()
	defer reader.Close()
	defer writer.Close()
	copyResult := make(chan error, 1)
	go func() {
		_, err := conn.PgConn().CopyTo(copyCtx, writer, "COPY ("+query+") TO STDOUT WITH (FORMAT CSV, HEADER)")
		// A query failure must reach the uploader so it cannot finish a partial object as a successful upload.
		writer.CloseWithError(err)
		copyResult <- err
	}()

	uploadErr := objects.Put(ctx, task.MinIOBucket, task.ObjectKey(".csv"), reader, -1)
	// Release a blocked writer before waiting for COPY to finish.
	reader.CloseWithError(uploadErr)
	if uploadErr != nil {
		// COPY may still be waiting for the database when the upload fails.
		cancelCopy()
	}
	copyErr := <-copyResult
	// Prefer the source error when the uploader is reporting the same pipe failure.
	if copyErr != nil && (uploadErr == nil || errors.Is(uploadErr, copyErr)) {
		return fmt.Errorf("export source PostgreSQL rows: %w", copyErr)
	}
	return uploadErr
}
