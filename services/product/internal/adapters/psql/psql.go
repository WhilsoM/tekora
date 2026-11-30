package psql

import (
	"context"
	"errors"
	"fmt"

	"github.com/WhilsoM/tekora/services/product/internal/core"
	productdb "github.com/WhilsoM/tekora/services/product/internal/db"

	"github.com/jackc/pgx/v5"
)

type productRepository struct {
	queries productdb.Querier
}

func NewProductRepository(queries productdb.Querier) *productRepository {
	return &productRepository{
		queries: queries,
	}
}

func (r *productRepository) GetProducts(
	ctx context.Context,
) ([]core.ProductItemShort, error) {
	products, err := r.queries.GetProducts(ctx)
	if err != nil {
		return nil, fmt.Errorf("get products: %w", err)
	}

	result := make([]core.ProductItemShort, len(products))

	for i, p := range products {
		result[i] = core.ProductItemShort{
			ID:    p.ID,
			Name:  p.Name,
			Price: p.Price,
		}
	}

	return result, nil
}

func (r *productRepository) GetProductByID(
	ctx context.Context,
	id int64,
) (core.ProductItem, error) {
	product, err := r.queries.GetProductByID(ctx, id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return core.ProductItem{}, core.ErrNotFoundProduct
		}

		return core.ProductItem{}, fmt.Errorf(
			"get product by id: %w",
			err,
		)
	}

	return core.ProductItem{
		ID:        product.ID,
		Name:      product.Name,
		Price:     product.Price,
		Category:  product.Category,
		Stock:     product.Stock,
		CreatedAt: product.CreatedAt,
		UpdatedAt: product.UpdatedAt,
	}, nil
}

func (r *productRepository) DeleteProductByID(
	ctx context.Context,
	id int64,
) error {
	affected, err := r.queries.DeleteProductByID(ctx, id)
	if err != nil {
		return fmt.Errorf("delete product by id: %w", err)
	}

	if affected == 0 {
		return core.ErrNotFoundProduct
	}

	return nil
}

func (r *productRepository) CreateProduct(
	ctx context.Context,
	payload core.CreateProductPayload,
) (core.ProductItem, error) {
	product, err := r.queries.CreateProduct(
		ctx,
		productdb.CreateProductParams{
			Name:     payload.Name,
			Price:    payload.Price,
			Category: payload.Category,
			Stock:    payload.Stock,
		},
	)
	if err != nil {
		return core.ProductItem{}, fmt.Errorf("create product: %w", err)
	}

	return core.ProductItem{
		ID:        product.ID,
		Name:      product.Name,
		Price:     product.Price,
		Category:  product.Category,
		Stock:     product.Stock,
		CreatedAt: product.CreatedAt,
		UpdatedAt: product.UpdatedAt,
	}, nil
}

func (r *productRepository) UpdateProductByID(
	ctx context.Context,
	id int64,
	payload core.UpdateProductPayload,
) (core.ProductItem, error) {
	product, err := r.queries.UpdateProductByID(
		ctx,
		productdb.UpdateProductByIDParams{
			ID:       id,
			Name:     payload.Name,
			Price:    payload.Price,
			Category: payload.Category,
			Stock:    payload.Stock,
		},
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return core.ProductItem{}, core.ErrNotFoundProduct
		}

		return core.ProductItem{}, fmt.Errorf(
			"update product by id: %w",
			err,
		)
	}

	return core.ProductItem{
		ID:        product.ID,
		Name:      product.Name,
		Price:     product.Price,
		Category:  product.Category,
		Stock:     product.Stock,
		CreatedAt: product.CreatedAt,
		UpdatedAt: product.UpdatedAt,
	}, nil
}
