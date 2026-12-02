package psql

import (
	"context"
	"fmt"

	"github.com/WhilsoM/tekora/services/product/internal/core"
	productdb "github.com/WhilsoM/tekora/services/product/internal/db"
	"github.com/jackc/pgx/v5/pgtype"
)

type productMediaRepository struct {
	queries productdb.Querier
}

func NewProductMediaRepository(
	queries productdb.Querier,
) *productMediaRepository {
	return &productMediaRepository{
		queries: queries,
	}
}

func (r *productMediaRepository) GetProductMediaByProductID(
	ctx context.Context,
	productID int64,
) ([]core.ProductMedia, error) {
	media, err := r.queries.GetProductMediaByProductID(
		ctx,
		productID,
	)
	if err != nil {
		return nil, fmt.Errorf(
			"get product media by product id: %w",
			err,
		)
	}

	result := make([]core.ProductMedia, 0, len(media))

	for _, m := range media {
		item, err := toCoreProductMedia(
			m.ID,
			m.ProductID,
			m.MediaType,
			m.ObjectKey,
			m.OriginalFilename,
			m.ContentType,
			m.Size,
			m.Position,
			m.CreatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("map product media: %w", err)
		}

		result = append(result, item)
	}

	return result, nil
}

func (r *productMediaRepository) CreateProductMedia(
	ctx context.Context,
	payload core.ProductMedia,
) (core.ProductMedia, error) {
	media, err := r.queries.CreateProductMedia(
		ctx,
		productdb.CreateProductMediaParams{
			ProductID:        payload.ProductID,
			MediaType:        string(payload.MediaType),
			ObjectKey:        payload.ObjectKey,
			OriginalFilename: &payload.OriginalFilename,
			ContentType:      payload.ContentType,
			Size:             payload.Size,
			Position:         int16(payload.Position),
		},
	)
	if err != nil {
		return core.ProductMedia{}, fmt.Errorf("create product media: %w", err)
	}

	result, err := toCoreProductMedia(
		media.ID,
		media.ProductID,
		media.MediaType,
		media.ObjectKey,
		media.OriginalFilename,
		media.ContentType,
		media.Size,
		media.Position,
		media.CreatedAt,
	)
	if err != nil {
		return core.ProductMedia{}, fmt.Errorf("map product media: %w", err)
	}

	return result, nil
}

func toCoreProductMedia(
	id pgtype.UUID,
	productID int64,
	mediaType string,
	objectKey string,
	originalFilename *string,
	contentType string,
	size int64,
	position int16,
	createdAt pgtype.Timestamptz,
) (core.ProductMedia, error) {
	if !id.Valid {
		return core.ProductMedia{}, fmt.Errorf("invalid media UUID")
	}

	if !createdAt.Valid {
		return core.ProductMedia{}, fmt.Errorf("invalid created_at")
	}

	filename := ""
	if originalFilename != nil {
		filename = *originalFilename
	}

	b := id.Bytes

	return core.ProductMedia{
		ID: fmt.Sprintf(
			"%x-%x-%x-%x-%x",
			b[0:4],
			b[4:6],
			b[6:8],
			b[8:10],
			b[10:16],
		),
		ProductID:        productID,
		MediaType:        core.MediaType(mediaType),
		ObjectKey:        objectKey,
		OriginalFilename: filename,
		ContentType:      contentType,
		Size:             size,
		Position:         position,
		CreatedAt:        createdAt.Time,
	}, nil
}
