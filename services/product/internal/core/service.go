package core

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"io"
	"time"
)

const productMediaURLTTL = time.Hour

type countingReader struct {
	r io.Reader
	n int64
}

func (r *countingReader) Read(p []byte) (int, error) {
	n, err := r.r.Read(p)
	r.n += int64(n)
	return n, err
}

type productRepository interface {
	GetProducts(context.Context) ([]ProductItemShort, error)
	GetProductByID(context.Context, int64) (ProductItem, error)
	DeleteProductByID(context.Context, int64) error
	CreateProduct(context.Context, CreateProductPayload) (ProductItem, error)
	UpdateProductByID(context.Context, int64, UpdateProductPayload) (ProductItem, error)
}
type productMediaRepository interface {
	GetProductMediaByProductID(
		context.Context,
		int64,
	) ([]ProductMedia, error)

	CreateProductMedia(
		context.Context,
		ProductMedia,
	) (ProductMedia, error)
}

type objectStorage interface {
	PutObject(
		context.Context,
		string,
		io.Reader,
		string,
		int64,
	) error

	DeleteObject(
		context.Context,
		string,
	) error

	PresignGetObject(
		context.Context,
		string,
		time.Duration,
	) (string, error)
}

type productService struct {
	repo      productRepository
	mediaRepo productMediaRepository
	storage   objectStorage
}

func NewProductService(
	repo productRepository,
	mediaRepo productMediaRepository,
	storage objectStorage,
) *productService {
	return &productService{
		repo:      repo,
		mediaRepo: mediaRepo,
		storage:   storage,
	}
}

func (svc *productService) GetProducts(
	ctx context.Context,
) ([]ProductItemShort, error) {
	products, err := svc.repo.GetProducts(ctx)
	if err != nil {
		return nil, err
	}

	for i := range products {
		if products[i].MainImageKey == "" {
			continue
		}

		url, err := svc.storage.PresignGetObject(
			ctx,
			products[i].MainImageKey,
			productMediaURLTTL,
		)
		if err != nil {
			return nil, fmt.Errorf(
				"presign main product image: %w",
				err,
			)
		}

		products[i].MainImageURL = url
	}

	return products, nil
}

func (svc *productService) GetProductByID(
	ctx context.Context,
	id int64,
) (ProductItem, error) {
	if id <= 0 {
		return ProductItem{}, &ValidationError{
			Field:   "id",
			Message: "must be greater than zero",
		}
	}

	product, err := svc.repo.GetProductByID(ctx, id)
	if err != nil {
		return ProductItem{}, err
	}

	for i := range product.Media {
		url, err := svc.storage.PresignGetObject(
			ctx,
			product.Media[i].ObjectKey,
			productMediaURLTTL,
		)
		if err != nil {
			return ProductItem{}, fmt.Errorf(
				"presign product media: %w",
				err,
			)
		}

		product.Media[i].URL = url
	}

	return product, nil
}

func (svc *productService) DeleteProductByID(ctx context.Context, id int64) error {
	if id <= 0 {
		return &ValidationError{
			Field:   "id",
			Message: "must be greater than zero",
		}
	}
	return svc.repo.DeleteProductByID(ctx, id)
}

func (svc *productService) CreateProduct(ctx context.Context, payload CreateProductPayload) (ProductItem, error) {
	if err := validateCreateProduct(&payload); err != nil {
		return ProductItem{}, err
	}

	return svc.repo.CreateProduct(ctx, payload)
}

func (svc *productService) UpdateProductByID(ctx context.Context, id int64, payload UpdateProductPayload) (ProductItem, error) {
	if id <= 0 {
		return ProductItem{}, &ValidationError{
			Field:   "id",
			Message: "must be greater than zero",
		}
	}

	payload, err := validateUpdateProduct(payload)
	if err != nil {
		return ProductItem{}, err
	}

	return svc.repo.UpdateProductByID(ctx, id, payload)
}

func (svc *productService) UploadProductMedia(
	ctx context.Context,
	payload UploadProductMediaPayload,
	body io.Reader,
) (ProductMedia, error) {
	validPayload, err := validateUploadProductMedia(payload, body)
	if err != nil {
		return ProductMedia{}, err
	}

	if _, err := svc.repo.GetProductByID(ctx, payload.ProductID); err != nil {
		return ProductMedia{}, fmt.Errorf(
			"check product before media upload: %w",
			err,
		)
	}

	objectKey, err := newProductMediaObjectKey(
		validPayload.ProductID,
		validPayload.MediaType,
	)
	if err != nil {
		return ProductMedia{}, err
	}

	countedBody := &countingReader{r: body}
	if err := svc.storage.PutObject(
		ctx,
		objectKey,
		countedBody,
		validPayload.ContentType,
		validPayload.Size,
	); err != nil {
		return ProductMedia{}, fmt.Errorf(
			"upload product media to S3: %w",
			err,
		)
	}
	// Consume the remaining stream and wait for EOF.
	if _, err := io.Copy(io.Discard, countedBody); err != nil {
		_ = svc.storage.DeleteObject(ctx, objectKey)

		return ProductMedia{}, fmt.Errorf(
			"read remaining upload data: %w",
			err,
		)
	}

	// Check the actual uploaded size.
	if countedBody.n != payload.Size {
		_ = svc.storage.DeleteObject(ctx, objectKey)

		return ProductMedia{}, &ValidationError{
			Field:   "size",
			Message: "does not match uploaded data",
		}
	}
	media := ProductMedia{
		ProductID:        validPayload.ProductID,
		MediaType:        validPayload.MediaType,
		ObjectKey:        objectKey,
		OriginalFilename: validPayload.OriginalFilename,
		ContentType:      validPayload.ContentType,
		Size:             validPayload.Size,
		Position:         validPayload.Position,
	}

	createdMedia, err := svc.mediaRepo.CreateProductMedia(
		ctx,
		media,
	)
	if err != nil {
		if cleanupErr := svc.storage.DeleteObject(ctx, objectKey); cleanupErr != nil {
			return ProductMedia{}, fmt.Errorf(
				"create media metadata: %w; cleanup S3 object: %v",
				err,
				cleanupErr,
			)
		}

		return ProductMedia{}, fmt.Errorf(
			"create media metadata: %w",
			err,
		)
	}

	return createdMedia, nil
}

func newProductMediaObjectKey(
	productID int64,
	mediaType MediaType,
) (string, error) {
	var id [16]byte

	if _, err := rand.Read(id[:]); err != nil {
		return "", fmt.Errorf("generate object key: %w", err)
	}

	var folder string

	switch mediaType {
	case MediaTypeImage:
		folder = "images"

	case MediaTypeVideo:
		folder = "videos"

	default:
		return "", fmt.Errorf("unsupported media type: %s", mediaType)
	}

	return fmt.Sprintf(
		"products/%d/%s/%s",
		productID,
		folder,
		hex.EncodeToString(id[:]),
	), nil
}
