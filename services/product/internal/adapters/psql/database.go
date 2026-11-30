package psql

import (
	"context"
	"fmt"
	"io/fs"
	"log/slog"

	"github.com/WhilsoM/tekora/services/product/internal/config"
	"github.com/jackc/pgx/v5/pgxpool"
)

func OpenDatabase(
	ctx context.Context,
	cfg config.PostgresConfig,
	migrationFS fs.FS,
	logger *slog.Logger,
) (*pgxpool.Pool, error) {
	pool, err := OpenPool(ctx, cfg)
	if err != nil {
		return nil, err
	}

	if err := RunMigrations(ctx, pool, migrationFS, logger); err != nil {
		pool.Close()

		return nil, fmt.Errorf("initialize database: %w", err)
	}

	return pool, nil
}
