package psql

import (
	"context"
	"errors"
	"path/filepath"
	"testing"

	"github.com/WhilsoM/tekora/services/product/internal/core"
	productdb "github.com/WhilsoM/tekora/services/product/internal/db"
	"github.com/WhilsoM/tekora/services/product/internal/testutils"

	"github.com/jackc/pgx/v5"
)

func setupTestRepository(
	t *testing.T,
) (*productdb.Queries, *productRepository) {
	t.Helper()

	migrationsDir := filepath.Join(
		"..",
		"..",
		"..",
		"migrations",
	)

	pool := testutils.NewPostgresTestContainer(t, migrationsDir)

	queries := productdb.New(pool)
	repo := NewProductRepository(queries)

	return queries, repo
}

func insertTestProduct(
	t *testing.T,
	queries *productdb.Queries,
	payload core.CreateProductPayload,
) int64 {
	t.Helper()

	product, err := queries.CreateProduct(
		context.Background(),
		productdb.CreateProductParams{
			Name:     payload.Name,
			Price:    payload.Price,
			Category: payload.Category,
			Stock:    payload.Stock,
		},
	)
	if err != nil {
		t.Fatalf("failed to insert test product: %v", err)
	}

	return product.ID
}

func TestGetProducts(t *testing.T) {
	queries, repo := setupTestRepository(t)

	firstID := insertTestProduct(t, queries, core.CreateProductPayload{
		Name:     "Mechanical Keyboard",
		Price:    99,
		Category: "Electronics",
		Stock:    10,
	})

	secondID := insertTestProduct(t, queries, core.CreateProductPayload{
		Name:     "Gaming Mouse",
		Price:    49,
		Category: "Electronics",
		Stock:    20,
	})

	got, err := repo.GetProducts(context.Background())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	want := []core.ProductItemShort{
		{
			ID:    secondID,
			Name:  "Gaming Mouse",
			Price: 49,
		},
		{
			ID:    firstID,
			Name:  "Mechanical Keyboard",
			Price: 99,
		},
	}

	if len(got) != len(want) {
		t.Fatalf("expected %d products, got %d", len(want), len(got))
	}

	for i := range want {
		if got[i] != want[i] {
			t.Errorf("product %d: expected %+v, got %+v", i, want[i], got[i])
		}
	}
}

func TestGetProducts_EmptyDatabase(t *testing.T) {
	_, repo := setupTestRepository(t)

	got, err := repo.GetProducts(context.Background())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(got) != 0 {
		t.Errorf("expected empty products slice, got %d products", len(got))
	}
}

func TestGetProductByID(t *testing.T) {
	queries, repo := setupTestRepository(t)

	id := insertTestProduct(t, queries, core.CreateProductPayload{
		Name:     "Mechanical Keyboard",
		Price:    99,
		Category: "Electronics",
		Stock:    10,
	})

	got, err := repo.GetProductByID(context.Background(), id)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if got.ID != id {
		t.Errorf("expected ID %d, got %d", id, got.ID)
	}

	if got.Name != "Mechanical Keyboard" {
		t.Errorf("unexpected name: %q", got.Name)
	}

	if got.Price != 99 {
		t.Errorf("expected price 99, got %d", got.Price)
	}

	if got.Category != "Electronics" {
		t.Errorf("unexpected category: %q", got.Category)
	}

	if got.Stock != 10 {
		t.Errorf("expected stock 10, got %d", got.Stock)
	}

	if got.CreatedAt.IsZero() || got.UpdatedAt.IsZero() {
		t.Error("expected timestamps to be populated")
	}
}

func TestGetProductByID_NotFound(t *testing.T) {
	_, repo := setupTestRepository(t)

	_, err := repo.GetProductByID(context.Background(), 999)

	if !errors.Is(err, core.ErrNotFoundProduct) {
		t.Errorf("expected ErrNotFoundProduct, got %v", err)
	}
}

func TestCreateProduct(t *testing.T) {
	queries, repo := setupTestRepository(t)

	payload := core.CreateProductPayload{
		Name:     "Mechanical Keyboard",
		Price:    99,
		Category: "Electronics",
		Stock:    10,
	}

	got, err := repo.CreateProduct(context.Background(), payload)
	if err != nil {
		t.Fatalf("failed to create product: %v", err)
	}

	if got.ID == 0 {
		t.Error("expected generated product ID, got 0")
	}

	if got.Name != payload.Name {
		t.Errorf("expected name %q, got %q", payload.Name, got.Name)
	}

	if got.Price != payload.Price {
		t.Errorf("expected price %d, got %d", payload.Price, got.Price)
	}

	if got.Category != payload.Category {
		t.Errorf("expected category %q, got %q", payload.Category, got.Category)
	}

	if got.Stock != payload.Stock {
		t.Errorf("expected stock %d, got %d", payload.Stock, got.Stock)
	}

	stored, err := queries.GetProductByID(context.Background(), got.ID)
	if err != nil {
		t.Fatalf("product was not persisted: %v", err)
	}

	if stored.Name != payload.Name {
		t.Errorf("expected stored name %q, got %q", payload.Name, stored.Name)
	}
}

func TestDeleteProductByID(t *testing.T) {
	queries, repo := setupTestRepository(t)

	id := insertTestProduct(t, queries, core.CreateProductPayload{
		Name:     "Mechanical Keyboard",
		Price:    99,
		Category: "Electronics",
		Stock:    10,
	})

	err := repo.DeleteProductByID(context.Background(), id)
	if err != nil {
		t.Fatalf("failed to delete product: %v", err)
	}

	_, err = queries.GetProductByID(context.Background(), id)

	if !errors.Is(err, pgx.ErrNoRows) {
		t.Errorf("expected pgx.ErrNoRows after deletion, got %v", err)
	}
}

func TestDeleteProductByID_NotFound(t *testing.T) {
	_, repo := setupTestRepository(t)

	err := repo.DeleteProductByID(context.Background(), 999)

	if !errors.Is(err, core.ErrNotFoundProduct) {
		t.Errorf("expected ErrNotFoundProduct, got %v", err)
	}
}

func TestUpdateProductByID(t *testing.T) {
	queries, repo := setupTestRepository(t)

	id := insertTestProduct(t, queries, core.CreateProductPayload{
		Name:     "Keyboard",
		Price:    99,
		Category: "Electronics",
		Stock:    10,
	})

	newName := "Mechanical Keyboard"
	newPrice := int32(150)

	payload := core.UpdateProductPayload{
		Name:  &newName,
		Price: &newPrice,
	}

	got, err := repo.UpdateProductByID(
		context.Background(),
		id,
		payload,
	)
	if err != nil {
		t.Fatalf("failed to update product: %v", err)
	}

	if got.ID != id {
		t.Errorf("expected ID %d, got %d", id, got.ID)
	}

	if got.Name != newName {
		t.Errorf("expected updated name %q, got %q", newName, got.Name)
	}

	if got.Price != newPrice {
		t.Errorf("expected updated price %d, got %d", newPrice, got.Price)
	}

	if got.Category != "Electronics" {
		t.Errorf("expected category to remain Electronics, got %q", got.Category)
	}

	if got.Stock != 10 {
		t.Errorf("expected stock to remain 10, got %d", got.Stock)
	}

	stored, err := queries.GetProductByID(context.Background(), id)
	if err != nil {
		t.Fatalf("failed to retrieve updated product: %v", err)
	}

	if stored.Name != newName || stored.Price != newPrice {
		t.Errorf("unexpected persisted product: %+v", stored)
	}
}

func TestUpdateProductByID_NotFound(t *testing.T) {
	_, repo := setupTestRepository(t)

	name := "New Keyboard"

	payload := core.UpdateProductPayload{
		Name: &name,
	}

	_, err := repo.UpdateProductByID(
		context.Background(),
		999,
		payload,
	)

	if !errors.Is(err, core.ErrNotFoundProduct) {
		t.Errorf("expected ErrNotFoundProduct, got %v", err)
	}
}
