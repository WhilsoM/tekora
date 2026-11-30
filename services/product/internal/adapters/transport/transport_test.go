package transport

import (
	"context"
	"errors"
	"testing"
	"time"

	productpb "github.com/WhilsoM/tekora/pkg/gen/product"
	"github.com/WhilsoM/tekora/services/product/internal/core"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func assertStatusCode(
	t *testing.T,
	err error,
	want codes.Code,
) {
	t.Helper()

	if err == nil {
		t.Fatalf("expected gRPC status %s, got nil", want)
	}

	if got := status.Code(err); got != want {
		t.Errorf("expected gRPC status %s, got %s: %v", want, got, err)
	}
}

type productServiceStub struct {
	getProductsFn    func(context.Context) ([]core.ProductItemShort, error)
	getProductByIDFn func(context.Context, int64) (core.ProductItem, error)
	deleteProductFn  func(context.Context, int64) error
	createProductFn  func(context.Context, core.CreateProductPayload) (core.ProductItem, error)
	updateProductFn  func(context.Context, int64, core.UpdateProductPayload) (core.ProductItem, error)
}

func (s *productServiceStub) GetProducts(ctx context.Context) ([]core.ProductItemShort, error) {
	if s.getProductsFn == nil {
		panic("unexpected call: GetProducts")
	}
	return s.getProductsFn(ctx)
}

func (s *productServiceStub) GetProductByID(ctx context.Context, id int64) (core.ProductItem, error) {
	if s.getProductByIDFn == nil {
		panic("unexpected call: GetProductByID")
	}
	return s.getProductByIDFn(ctx, id)
}

func (s *productServiceStub) DeleteProductByID(ctx context.Context, id int64) error {
	if s.deleteProductFn == nil {
		panic("unexpected call: DeleteProductByID")
	}
	return s.deleteProductFn(ctx, id)
}

func (s *productServiceStub) CreateProduct(ctx context.Context, payload core.CreateProductPayload) (core.ProductItem, error) {
	if s.createProductFn == nil {
		panic("unexpected call: CreateProduct")
	}
	return s.createProductFn(ctx, payload)
}

func (s *productServiceStub) UpdateProductByID(
	ctx context.Context,
	id int64,
	payload core.UpdateProductPayload,
) (core.ProductItem, error) {
	if s.updateProductFn == nil {
		panic("unexpected call: UpdateProductByID")
	}
	return s.updateProductFn(ctx, id, payload)
}

func testProduct() core.ProductItem {
	return core.ProductItem{
		ID:        42,
		Name:      "Mechanical Keyboard",
		Price:     149,
		Category:  "Electronics",
		Stock:     15,
		CreatedAt: time.Date(2026, 11, 23, 10, 0, 0, 0, time.UTC),
		UpdatedAt: time.Date(2026, 11, 23, 11, 0, 0, 0, time.UTC),
	}
}

func assertProduct(t *testing.T, got *productpb.ProductItem, want core.ProductItem) {
	t.Helper()

	if got == nil {
		t.Fatal("expected product, got nil")
	}

	if got.Id != want.ID {
		t.Errorf("expected ID %d, got %d", want.ID, got.Id)
	}

	if got.Name != want.Name {
		t.Errorf("expected name %q, got %q", want.Name, got.Name)
	}

	if got.Price != want.Price {
		t.Errorf("expected price %v, got %v", want.Price, got.Price)
	}

	if got.Category != want.Category {
		t.Errorf("expected category %q, got %q", want.Category, got.Category)
	}

	if got.Stock != want.Stock {
		t.Errorf("expected stock %v, got %v", want.Stock, got.Stock)
	}

	if got.CreatedAt == nil || !got.CreatedAt.AsTime().Equal(want.CreatedAt) {
		t.Errorf("unexpected CreatedAt: %v", got.CreatedAt)
	}

	if got.UpdatedAt == nil || !got.UpdatedAt.AsTime().Equal(want.UpdatedAt) {
		t.Errorf("unexpected UpdatedAt: %v", got.UpdatedAt)
	}
}

func TestProductServer_GetProducts(t *testing.T) {
	expectedProducts := []core.ProductItemShort{
		{ID: 1, Name: "Keyboard", Price: 99},
		{ID: 2, Name: "Mouse", Price: 49},
	}

	fakeService := &productServiceStub{
		getProductsFn: func(context.Context) ([]core.ProductItemShort, error) {
			return expectedProducts, nil
		},
	}

	server := NewProductServer(fakeService)

	got, err := server.GetProducts(
		context.Background(),
		&productpb.GetProductsRequest{},
	)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if got == nil {
		t.Fatal("expected response, got nil")
	}

	if len(got.Items) != len(expectedProducts) {
		t.Fatalf("expected %d products, got %d", len(expectedProducts), len(got.Items))
	}

	for i, want := range expectedProducts {
		if got.Items[i].Id != want.ID {
			t.Errorf("item %d: expected ID %d, got %d", i, want.ID, got.Items[i].Id)
		}

		if got.Items[i].Name != want.Name {
			t.Errorf("item %d: expected name %q, got %q", i, want.Name, got.Items[i].Name)
		}

		if got.Items[i].Price != want.Price {
			t.Errorf("item %d: expected price %d, got %d", i, want.Price, got.Items[i].Price)
		}
	}
}

func TestProductServer_GetProducts_ServiceError(t *testing.T) {
	serviceErr := errors.New("database unavailable")

	server := NewProductServer(&productServiceStub{
		getProductsFn: func(context.Context) ([]core.ProductItemShort, error) {
			return nil, serviceErr
		},
	})

	got, err := server.GetProducts(
		context.Background(),
		&productpb.GetProductsRequest{},
	)

	assertStatusCode(t, err, codes.Internal)

	if got != nil {
		t.Errorf("expected nil response, got %v", got)
	}
}

func TestProductServer_GetProductByID(t *testing.T) {
	expectedProduct := testProduct()

	var receivedID int64

	server := NewProductServer(&productServiceStub{
		getProductByIDFn: func(_ context.Context, id int64) (core.ProductItem, error) {
			receivedID = id
			return expectedProduct, nil
		},
	})

	req := &productpb.GetProductByIDRequest{Id: 42}

	got, err := server.GetProductByID(context.Background(), req)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if receivedID != req.Id {
		t.Errorf("expected service ID %d, got %d", req.Id, receivedID)
	}

	if got == nil {
		t.Fatal("expected response, got nil")
	}

	assertProduct(t, got.Item, expectedProduct)
}

func TestProductServer_GetProductByID_ServiceError(t *testing.T) {
	server := NewProductServer(&productServiceStub{
		getProductByIDFn: func(
			context.Context,
			int64,
		) (core.ProductItem, error) {
			return core.ProductItem{}, core.ErrNotFoundProduct
		},
	})

	got, err := server.GetProductByID(
		context.Background(),
		&productpb.GetProductByIDRequest{Id: 42},
	)

	assertStatusCode(t, err, codes.NotFound)

	if got != nil {
		t.Errorf("expected nil response, got %v", got)
	}
}

func TestProductServer_DeleteProductByID(t *testing.T) {
	var receivedID int64

	server := NewProductServer(&productServiceStub{
		deleteProductFn: func(_ context.Context, id int64) error {
			receivedID = id
			return nil
		},
	})

	req := &productpb.DeleteProductByIDRequest{Id: 42}

	got, err := server.DeleteProductByID(context.Background(), req)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if receivedID != req.Id {
		t.Errorf("expected ID %d, got %d", req.Id, receivedID)
	}

	if got == nil {
		t.Fatal("expected response, got nil")
	}

	if !got.IsSuccess {
		t.Error("expected IsSuccess to be true")
	}

	if got.Message != "successfully deleted" {
		t.Errorf("unexpected message: %q", got.Message)
	}
}

func TestProductServer_DeleteProductByID_ServiceError(t *testing.T) {
	serviceErr := errors.New("delete failed")

	server := NewProductServer(&productServiceStub{
		deleteProductFn: func(context.Context, int64) error {
			return serviceErr
		},
	})

	got, err := server.DeleteProductByID(
		context.Background(),
		&productpb.DeleteProductByIDRequest{Id: 42},
	)

	assertStatusCode(t, err, codes.Internal)

	if got != nil {
		t.Errorf("expected nil response, got %v", got)
	}
}

func TestProductServer_CreateProduct(t *testing.T) {
	expectedProduct := testProduct()

	var receivedPayload core.CreateProductPayload

	server := NewProductServer(&productServiceStub{
		createProductFn: func(
			_ context.Context,
			payload core.CreateProductPayload,
		) (core.ProductItem, error) {
			receivedPayload = payload
			return expectedProduct, nil
		},
	})

	req := &productpb.CreateProductRequest{
		Name:     "Mechanical Keyboard",
		Price:    149,
		Category: "Electronics",
		Stock:    15,
	}

	got, err := server.CreateProduct(context.Background(), req)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if receivedPayload.Name != req.Name {
		t.Errorf("expected name %q, got %q", req.Name, receivedPayload.Name)
	}

	if receivedPayload.Price != req.Price {
		t.Errorf("expected price %d, got %d", req.Price, receivedPayload.Price)
	}

	if receivedPayload.Category != req.Category {
		t.Errorf("expected category %q, got %q", req.Category, receivedPayload.Category)
	}

	if receivedPayload.Stock != req.Stock {
		t.Errorf("expected stock %d, got %d", req.Stock, receivedPayload.Stock)
	}

	if got == nil {
		t.Fatal("expected response, got nil")
	}

	assertProduct(t, got.Item, expectedProduct)
}

func TestProductServer_CreateProduct_ServiceError(t *testing.T) {
	serviceErr := errors.New("create failed")

	server := NewProductServer(&productServiceStub{
		createProductFn: func(
			context.Context,
			core.CreateProductPayload,
		) (core.ProductItem, error) {
			return core.ProductItem{}, serviceErr
		},
	})

	got, err := server.CreateProduct(
		context.Background(),
		&productpb.CreateProductRequest{
			Name:     "Keyboard",
			Price:    99,
			Category: "Electronics",
			Stock:    10,
		},
	)

	assertStatusCode(t, err, codes.Internal)

	if got != nil {
		t.Errorf("expected nil response, got %v", got)
	}
}

func TestProductServer_UpdateProductByID(t *testing.T) {
	expectedProduct := testProduct()

	name := "Updated Keyboard"
	price := int32(199)
	category := "Hardware"
	stock := int32(20)

	var receivedID int64
	var receivedPayload core.UpdateProductPayload

	server := NewProductServer(&productServiceStub{
		updateProductFn: func(
			_ context.Context,
			id int64,
			payload core.UpdateProductPayload,
		) (core.ProductItem, error) {
			receivedID = id
			receivedPayload = payload
			return expectedProduct, nil
		},
	})

	req := &productpb.UpdateProductByIDRequest{
		Id:       42,
		Name:     &name,
		Price:    &price,
		Category: &category,
		Stock:    &stock,
	}

	got, err := server.UpdateProductByID(context.Background(), req)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if receivedID != req.Id {
		t.Errorf("expected ID %d, got %d", req.Id, receivedID)
	}

	if receivedPayload.Name == nil || *receivedPayload.Name != name {
		t.Errorf("unexpected Name: %v", receivedPayload.Name)
	}

	if receivedPayload.Price == nil || *receivedPayload.Price != price {
		t.Errorf("unexpected Price: %v", receivedPayload.Price)
	}

	if receivedPayload.Category == nil || *receivedPayload.Category != category {
		t.Errorf("unexpected Category: %v", receivedPayload.Category)
	}

	if receivedPayload.Stock == nil || *receivedPayload.Stock != stock {
		t.Errorf("unexpected Stock: %v", receivedPayload.Stock)
	}

	if got == nil {
		t.Fatal("expected response, got nil")
	}

	assertProduct(t, got.Item, expectedProduct)
}

func TestProductServer_UpdateProductByID_EmptyPayload(t *testing.T) {
	var receivedPayload core.UpdateProductPayload

	server := NewProductServer(&productServiceStub{
		updateProductFn: func(
			_ context.Context,
			_ int64,
			payload core.UpdateProductPayload,
		) (core.ProductItem, error) {
			receivedPayload = payload
			return core.ProductItem{}, core.ErrNoFieldsToUpdate
		},
	})

	got, err := server.UpdateProductByID(
		context.Background(),
		&productpb.UpdateProductByIDRequest{Id: 42},
	)

	assertStatusCode(t, err, codes.InvalidArgument)

	if got != nil {
		t.Errorf("expected nil response, got %v", got)
	}

	if receivedPayload.Name != nil ||
		receivedPayload.Price != nil ||
		receivedPayload.Category != nil ||
		receivedPayload.Stock != nil {
		t.Error("expected empty update payload")
	}
}

func TestProductServer_UpdateProductByID_ServiceError(t *testing.T) {
	serviceErr := errors.New("update failed")

	name := "Updated Keyboard"

	server := NewProductServer(&productServiceStub{
		updateProductFn: func(
			context.Context,
			int64,
			core.UpdateProductPayload,
		) (core.ProductItem, error) {
			return core.ProductItem{}, serviceErr
		},
	})

	got, err := server.UpdateProductByID(
		context.Background(),
		&productpb.UpdateProductByIDRequest{
			Id:   42,
			Name: &name,
		},
	)

	assertStatusCode(t, err, codes.Internal)

	if got != nil {
		t.Errorf("expected nil response, got %v", got)
	}
}
