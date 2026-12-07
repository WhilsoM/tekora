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
			ID:           p.ID,
			Name:         p.Name,
			Price:        p.Price,
			MainImageKey: p.MainImageKey,
		}
	}

	return result, nil
}

func (r *productRepository) GetProductByID(
	ctx context.Context,
	id int64,
) (core.ProductItem, error) {
	rows, err := r.queries.GetProductByIDWithMedia(ctx, id)
	if err != nil {
		return core.ProductItem{}, fmt.Errorf(
			"get product with media: %w",
			err,
		)
	}

	if len(rows) == 0 {
		return core.ProductItem{}, core.ErrNotFoundProduct
	}

	first := rows[0]

	result := core.ProductItem{
		ID:        first.ID,
		Name:      first.Name,
		Price:     first.Price,
		Category:  first.Category,
		Stock:     first.Stock,
		CreatedAt: first.CreatedAt,
		UpdatedAt: first.UpdatedAt,
		Media:     make([]core.ProductMedia, 0, len(rows)),
	}

	for _, row := range rows {
		if row.ObjectKey == "" {
			continue
		}

		media, err := toCoreProductMedia(
			row.MediaID,
			row.ID,
			row.MediaType,
			row.ObjectKey,
			row.OriginalFilename,
			row.ContentType,
			row.MediaSize,
			row.MediaPosition,
			row.MediaCreatedAt,
		)
		if err != nil {
			return core.ProductItem{}, fmt.Errorf(
				"map product media: %w",
				err,
			)
		}

		result.Media = append(result.Media, media)
	}

	return result, nil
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
