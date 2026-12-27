package order

import (
	"time"

	orderpb "github.com/WhilsoM/tekora/pkg/gen/order"
)

const orderHandlerTimeout = 5 * time.Second

type OrderClient struct {
	client orderpb.OrderServiceClient
}

func NewOrderClient(client orderpb.OrderServiceClient) *OrderClient {
	return &OrderClient{
		client,
	}
}

func (c *OrderClient) Test() {

	_ = orderHandlerTimeout
}
