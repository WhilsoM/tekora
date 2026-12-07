package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"log/slog"
	"net"
	"os"
	"os/signal"
	"syscall"
	"time"

	userpb "github.com/WhilsoM/tekora/pkg/gen/user"
	"github.com/WhilsoM/tekora/services/user/internal/adapters/psql"
	"github.com/WhilsoM/tekora/services/user/internal/adapters/transport"
	"github.com/WhilsoM/tekora/services/user/internal/config"
	"github.com/WhilsoM/tekora/services/user/internal/core"
	userdb "github.com/WhilsoM/tekora/services/user/internal/db"
	usermigrations "github.com/WhilsoM/tekora/services/user/migrations"

	"github.com/jackc/pgx/v5/pgxpool"
	"google.golang.org/grpc"
	"google.golang.org/grpc/health"

	healthpb "google.golang.org/grpc/health/grpc_health_v1"
)

const (
	startupTimeout          = 2 * time.Minute
	gracefulShutdownTimeout = 20 * time.Second
)

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))
	cfg := config.MustConfig("services/user/.env")

	shutdownCtx, stop := signal.NotifyContext(
		context.Background(),
		os.Interrupt,
		syscall.SIGTERM,
	)
	defer stop()

	pool, err := initializeDatabase(shutdownCtx, cfg, logger, cfg.Postgres.DBSchema)
	if err != nil {
		return err
	}
	defer pool.Close()

	listener, err := net.Listen("tcp", cfg.GrpcAddr) // #nosec G102 -- intentionally exposed inside the private Docker network
	if err != nil {
		return fmt.Errorf("listen grpc: %w", err)
	}
	defer func() {
		if err := listener.Close(); err != nil && !errors.Is(err, net.ErrClosed) {
			logger.Error("failed to close grpc listener", "error", err)
		}
	}()

	grpcServer := newGRPCServer(pool)

	logger.Info("user grpc server started", "address", cfg.GrpcAddr)

	serveErr := make(chan error, 1)

	go func() {
		serveErr <- grpcServer.Serve(listener)
	}()

	select {
	case err := <-serveErr:
		if err != nil && !errors.Is(err, grpc.ErrServerStopped) {
			return fmt.Errorf("serve grpc: %w", err)
		}

	case <-shutdownCtx.Done():
		logger.Info("shutdown signal received")
		gracefulShutdown(grpcServer, logger)
	}

	return nil
}

func initializeDatabase(
	parent context.Context,
	cfg *config.Config,
	logger *slog.Logger,
	schema string,
) (*pgxpool.Pool, error) {
	ctx, cancel := context.WithTimeout(parent, startupTimeout)
	defer cancel()

	pool, err := psql.OpenDatabase(
		ctx,
		cfg.Postgres,
		usermigrations.FS,
		logger,
		schema,
	)
	if err != nil {
		return nil, fmt.Errorf("initialize user database: %w", err)
	}

	logger.Info("user database initialized")

	return pool, nil
}

func newGRPCServer(pool *pgxpool.Pool) *grpc.Server {
	queries := userdb.New(pool)

	repo := psql.NewUserRepository(queries)
	svc := core.NewUserService(repo)
	handler := transport.NewUserServer(svc)

	grpcServer := grpc.NewServer()

	healthServer := health.NewServer()

	healthpb.RegisterHealthServer(
		grpcServer,
		healthServer,
	)

	healthServer.SetServingStatus(
		"",
		healthpb.HealthCheckResponse_SERVING,
	)

	userpb.RegisterUserServiceServer(grpcServer, handler)

	return grpcServer
}

func gracefulShutdown(
	server *grpc.Server,
	logger *slog.Logger,
) {
	done := make(chan struct{})

	go func() {
		server.GracefulStop()
		close(done)
	}()

	timer := time.NewTimer(gracefulShutdownTimeout)
	defer timer.Stop()

	select {
	case <-done:
		logger.Info("grpc server stopped gracefully")

	case <-timer.C:
		logger.Warn("graceful shutdown timeout, forcing stop")

		server.Stop()
		<-done

		logger.Info("grpc server stopped forcefully")
	}
}
