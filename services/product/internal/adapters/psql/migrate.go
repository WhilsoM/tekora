package psql

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"log/slog"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/jackc/pgx/v5/stdlib"
	"github.com/pressly/goose/v3"
	"github.com/pressly/goose/v3/lock"
)

func RunMigrations(
	ctx context.Context,
	pool *pgxpool.Pool,
	migrationFS fs.FS,
	logger *slog.Logger,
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

	migrationDB := stdlib.OpenDBFromPool(pool)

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
		goose.WithTableName("product_goose_db_version"),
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
