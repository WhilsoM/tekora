package main

import (
	"log/slog"
	"os"

	"github.com/WhilsoM/tekora/services/order/internal/adapters/psql"
	"github.com/WhilsoM/tekora/services/order/internal/adapters/transport"
	"github.com/WhilsoM/tekora/services/order/internal/config"
	"github.com/WhilsoM/tekora/services/order/internal/core"
)

func main() {
	_ = config.MustConfig("services/order/.env")

	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))

	logger.Info("hello from order service")

	repo := psql.NewOrderRepository()
	svc := core.NewOrderService(repo)
	_ = transport.NewOrderServer(svc)

}
