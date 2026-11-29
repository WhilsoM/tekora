package psql

import (
	"context"
	"fmt"
	"io/fs"
	"log/slog"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/WhilsoM/tekora/services/user/internal/config"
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
		return nil, fmt.Errorf("initialize user database: %w", err)
	}

	return pool, nil
}
