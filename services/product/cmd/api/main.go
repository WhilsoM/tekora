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

	productpb "github.com/WhilsoM/tekora/pkg/gen/product"
	"github.com/WhilsoM/tekora/services/product/internal/adapters/psql"
	"github.com/WhilsoM/tekora/services/product/internal/adapters/storage"
	"github.com/WhilsoM/tekora/services/product/internal/adapters/transport"
	"github.com/WhilsoM/tekora/services/product/internal/config"
	"github.com/WhilsoM/tekora/services/product/internal/core"
	productdb "github.com/WhilsoM/tekora/services/product/internal/db"
	productmigrations "github.com/WhilsoM/tekora/services/product/migrations"

	"google.golang.org/grpc"
)

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	cfg := config.MustConfig("services/product/.env")
	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))

	shutdownCtx, stop := signal.NotifyContext(
		context.Background(),
		os.Interrupt,
		syscall.SIGTERM,
	)
	defer stop()

	startupCtx, cancel := context.WithTimeout(
		shutdownCtx,
		10*time.Minute,
	)
	defer cancel()

	pool, err := psql.OpenDatabase(
		startupCtx,
		cfg.Postgres,
		productmigrations.FS,
		logger,
		cfg.Postgres.DBSchema,
	)
	if err != nil {
		return fmt.Errorf("initialize database: %w", err)
	}
	defer pool.Close()

	logger.Info("PostgreSQL ready")

	_, err = storage.NewStorageS3Client(context.Background())
	if err != nil {
		logger.Error("failed to initialize S3", "error", err)
	} else {
		logger.Info("successfully connected to RustFS S3")
	}

	port := ":50052"

	listener, err := net.Listen("tcp", port) // #nosec G102 -- intentionally exposed inside the private Docker network
	if err != nil {
		return fmt.Errorf("listen tcp: %w", err)
	}
	defer func() {
		if err := listener.Close(); err != nil {
			logger.Error("failed to close listener in product", "error", err)
		}
	}()

	queries := productdb.New(pool)

	repo := psql.NewProductRepository(queries)
	svc := core.NewProductService(repo)
	grpcTransport := transport.NewProductServer(svc)

	grpcServer := grpc.NewServer()
	productpb.RegisterProductServiceServer(grpcServer, grpcTransport)

	logger.Info("product grpc server started", "addr", cfg.GrpcAddr)

	serveErr := make(chan error, 1)

	go func() {
		serveErr <- grpcServer.Serve(listener)
	}()

	select {
	case err := <-serveErr:
		if err != nil && !errors.Is(err, grpc.ErrServerStopped) {
			return err
		}

	case <-shutdownCtx.Done():
		logger.Info("shutdown signal received")
	}

	logger.Info("graceful shutdown started")

	shutdownDone := make(chan struct{})

	go func() {
		grpcServer.GracefulStop()
		close(shutdownDone)
	}()

	select {
	case <-shutdownDone:
		logger.Info("grpc server stopped gracefully")

	case <-time.After(20 * time.Second):
		logger.Warn("graceful shutdown timeout, forcing stop")

		grpcServer.Stop()
		<-shutdownDone
	}

	return nil
}
