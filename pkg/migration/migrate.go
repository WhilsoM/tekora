package migration

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"log/slog"
	"regexp"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/jackc/pgx/v5/stdlib"
	"github.com/pressly/goose/v3"
	"github.com/pressly/goose/v3/lock"
)

var schemaNamePattern = regexp.MustCompile(`^[a-z][a-z0-9_]*$`)

func validateSchemaName(schema string) error {
	if !schemaNamePattern.MatchString(schema) {
		return fmt.Errorf("invalid schema name: %q", schema)
	}

	return nil
}

func RunMigrations(
	ctx context.Context,
	pool *pgxpool.Pool,
	migrationFS fs.FS,
	logger *slog.Logger,
	schema string,
) (retErr error) {
	if pool == nil {
		return errors.New("postgres pool is nil")
	}

	if migrationFS == nil {
		return errors.New("migration filesystem is nil")
	}

	if logger == nil {
		logger = slog.Default()
	}

	if err := validateSchemaName(schema); err != nil {
		return err
	}

	migrationDB := stdlib.OpenDBFromPool(pool)

	if _, err := migrationDB.ExecContext(
		ctx,
		"CREATE SCHEMA IF NOT EXISTS "+schema,
	); err != nil {
		_ = migrationDB.Close()
		return fmt.Errorf("create schema %s: %w", schema, err)
	}

	locker, err := lock.NewPostgresSessionLocker()
	if err != nil {
		_ = migrationDB.Close()
		return fmt.Errorf("create postgres migration locker: %w", err)
	}

	provider, err := goose.NewProvider(
		goose.DialectPostgres,
		migrationDB,
		migrationFS,
		goose.WithSessionLocker(locker),
		goose.WithTableName(schema+".goose_db_version"),
		goose.WithSlog(logger),
	)
	if err != nil {
		_ = migrationDB.Close()
		return fmt.Errorf("create goose provider: %w", err)
	}

	defer func() {
		if err := provider.Close(); err != nil {
			retErr = errors.Join(
				retErr,
				fmt.Errorf("close goose provider: %w", err),
			)
		}
	}()

	results, err := provider.Up(ctx)
	if err != nil {
		return fmt.Errorf("apply postgres migrations: %w", err)
	}

	logger.Info(
		"database migrations completed",
		"applied", len(results),
	)

	return nil
}
