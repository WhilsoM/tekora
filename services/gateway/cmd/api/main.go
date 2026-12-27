package main

import (
	"fmt"
	"log"
	"log/slog"
	"net/http"
	"os"
	"time"

	productpb "github.com/WhilsoM/tekora/pkg/gen/product"
	userpb "github.com/WhilsoM/tekora/pkg/gen/user"
	grpcconn "github.com/WhilsoM/tekora/services/gateway/internal/clients/grpc_conn"
	"github.com/WhilsoM/tekora/services/gateway/internal/clients/product"
	"github.com/WhilsoM/tekora/services/gateway/internal/clients/user"
	"github.com/WhilsoM/tekora/services/gateway/internal/config"
	"github.com/WhilsoM/tekora/services/gateway/internal/myjwt"
	"github.com/go-chi/cors"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

func main() {
	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))

	if err := run(logger); err != nil {
		log.Fatal(err)
	}
}

func run(logger *slog.Logger) error {
	cfg := config.MustConfig("services/gateway/.env")

	tokenManager, err := myjwt.NewManager(
		cfg.AccessSecretKey,
		cfg.RefreshSecretKey,
	)
	if err != nil {
		logger.Error("failed initialize token manager", "error", err)
		return fmt.Errorf("initialize token manager: %w", err)
	}

	userConn, err := grpcconn.NewConnection(cfg.UserGRPCAddr)
	if err != nil {
		logger.Error("failed to connect to user service", "error", err)
		return fmt.Errorf("connect to user service: %w", err)
	}
	defer grpcconn.CloseConnection(userConn)

	productConn, err := grpcconn.NewConnection(cfg.ProductGRPCAddr)
	if err != nil {
		logger.Error("failed to connect to product service", "error", err)
		return fmt.Errorf("connect to product service: %w", err)
	}
	defer grpcconn.CloseConnection(productConn)

	// User service
	userServiceClient := userpb.NewUserServiceClient(userConn)
	userHandler := user.NewUserClient(userServiceClient, tokenManager)

	// Product service
	productServiceClient := productpb.NewProductServiceClient(productConn)
	productHandler := product.NewProductClient(productServiceClient)

	router := chi.NewRouter()

	router.Use(cors.Handler(cors.Options{
		AllowedOrigins: []string{
			"http://localhost:5500",
		},
		AllowedMethods: []string{
			http.MethodGet,
			http.MethodPost,
			http.MethodPut,
			http.MethodPatch,
			http.MethodDelete,
			http.MethodOptions,
		},
		AllowedHeaders: []string{
			"Accept",
			"Authorization",
			"Content-Type",
		},
		ExposedHeaders: []string{
			"Content-Length",
		},
		AllowCredentials: true,
		MaxAge:           300,
	}))

	router.Use(middleware.RequestID)
	router.Use(middleware.Logger)
	router.Use(middleware.Recoverer)

	router.Route("/api", func(r chi.Router) {
		userHandler.InitUserHandlers(r)
		productHandler.InitProductHandlers(r)
	})

	server := &http.Server{
		Addr:              cfg.HTTPAddr,
		Handler:           router,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      time.Minute,
		IdleTimeout:       time.Minute,
	}

	logger.Info("Gateway started", "port", cfg.HTTPAddr)

	return server.ListenAndServe()
}
