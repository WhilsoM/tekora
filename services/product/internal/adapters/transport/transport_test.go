package transport

import (
	"bytes"
	"context"
	"errors"
	"io"
	"testing"
	"time"

	productpb "github.com/WhilsoM/tekora/pkg/gen/product"
	"github.com/WhilsoM/tekora/services/product/internal/core"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
)

type uploadProductMediaStreamStub struct {
	ctx context.Context

	requests []*productpb.UploadProductMediaRequest
	next     int

	response *productpb.UploadProductMediaResponse
}

func (s *uploadProductMediaStreamStub) Recv() (
	*productpb.UploadProductMediaRequest,
	error,
) {
	if s.next >= len(s.requests) {
		return nil, io.EOF
	}

	req := s.requests[s.next]
	s.next++

	return req, nil
}

func (s *uploadProductMediaStreamStub) SendAndClose(
	response *productpb.UploadProductMediaResponse,
) error {
	s.response = response
	return nil
}

func (s *uploadProductMediaStreamStub) SetHeader(metadata.MD) error {
	return nil
}

func (s *uploadProductMediaStreamStub) SendHeader(metadata.MD) error {
	return nil
}

func (s *uploadProductMediaStreamStub) SetTrailer(metadata.MD) {
}

func (s *uploadProductMediaStreamStub) Context() context.Context {
	return s.ctx
}

func (s *uploadProductMediaStreamStub) SendMsg(any) error {
	return nil
}

func (s *uploadProductMediaStreamStub) RecvMsg(any) error {
	return nil
}

func TestProductServer_UploadProductMedia(t *testing.T) {
	fileContent := []byte("fake image content")

	var receivedPayload core.UploadProductMediaPayload
	var receivedBody []byte

	server := NewProductServer(&productServiceStub{
		uploadProductMediaFn: func(
			_ context.Context,
			payload core.UploadProductMediaPayload,
			body io.Reader,
		) (core.ProductMedia, error) {
			receivedPayload = payload

			data, err := io.ReadAll(body)
			if err != nil {
				return core.ProductMedia{}, err
			}

			receivedBody = data

			return core.ProductMedia{
				ID:        "media-uuid",
				ProductID: payload.ProductID,
				ObjectKey: "products/42/images/test-image",
			}, nil
		},
	})

	stream := &uploadProductMediaStreamStub{
		ctx: context.Background(),
		requests: []*productpb.UploadProductMediaRequest{
			{
				Payload: &productpb.UploadProductMediaRequest_Metadata{
					Metadata: &productpb.UploadProductMediaMetadata{
						ProductId:        42,
						MediaType:        productpb.ProductMediaType_PRODUCT_MEDIA_TYPE_IMAGE,
						OriginalFilename: "photo.jpg",
						ContentType:      "image/jpeg",
						Size:             int64(len(fileContent)),
						Position:         0,
					},
				},
			},
			{
				Payload: &productpb.UploadProductMediaRequest_Chunk{
					Chunk: &productpb.UploadProductMediaChunk{
						Data: fileContent[:5],
					},
				},
			},
			{
				Payload: &productpb.UploadProductMediaRequest_Chunk{
					Chunk: &productpb.UploadProductMediaChunk{
						Data: fileContent[5:],
					},
				},
			},
		},
	}

	err := server.UploadProductMedia(stream)
	if err != nil {
		t.Fatalf("unexpected upload error: %v", err)
	}

	// Verify metadata.
	if receivedPayload.ProductID != 42 {
		t.Errorf(
			"expected product ID 42, got %d",
			receivedPayload.ProductID,
		)
	}

	if receivedPayload.MediaType != core.MediaTypeImage {
		t.Errorf(
			"expected image media type, got %s",
			receivedPayload.MediaType,
		)
	}

	if receivedPayload.OriginalFilename != "photo.jpg" {
		t.Errorf(
			"unexpected filename: %s",
			receivedPayload.OriginalFilename,
		)
	}

	if receivedPayload.ContentType != "image/jpeg" {
		t.Errorf(
			"unexpected content type: %s",
			receivedPayload.ContentType,
		)
	}

	if receivedPayload.Size != int64(len(fileContent)) {
		t.Errorf(
			"expected size %d, got %d",
			len(fileContent),
			receivedPayload.Size,
		)
	}

	// Verify streamed file content.
	if !bytes.Equal(receivedBody, fileContent) {
		t.Errorf(
			"unexpected uploaded body: %q",
			receivedBody,
		)
	}

	// Verify response.
	if stream.response == nil {
		t.Fatal("expected upload response")
	}

	if stream.response.GetMediaId() != "media-uuid" {
		t.Errorf(
			"unexpected media ID: %s",
			stream.response.GetMediaId(),
		)
	}

	if stream.response.GetObjectKey() != "products/42/images/test-image" {
		t.Errorf(
			"unexpected object key: %s",
			stream.response.GetObjectKey(),
		)
	}
}

func TestProductServer_UploadProductMedia_MissingMetadata(t *testing.T) {
	server := NewProductServer(&productServiceStub{})

	stream := &uploadProductMediaStreamStub{
		ctx: context.Background(),
	}

	err := server.UploadProductMedia(stream)

	assertStatusCode(t, err, codes.InvalidArgument)
}

func TestProductServer_UploadProductMedia_InvalidMediaType(t *testing.T) {
	server := NewProductServer(&productServiceStub{})

	stream := &uploadProductMediaStreamStub{
		ctx: context.Background(),
		requests: []*productpb.UploadProductMediaRequest{
			{
				Payload: &productpb.UploadProductMediaRequest_Metadata{
					Metadata: &productpb.UploadProductMediaMetadata{
						ProductId: 42,
						MediaType: productpb.ProductMediaType_PRODUCT_MEDIA_TYPE_UNSPECIFIED,
					},
				},
			},
		},
	}

	err := server.UploadProductMedia(stream)

	assertStatusCode(t, err, codes.InvalidArgument)
}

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
	getProductsFn        func(context.Context) ([]core.ProductItemShort, error)
	getProductByIDFn     func(context.Context, int64) (core.ProductItem, error)
	deleteProductFn      func(context.Context, int64) error
	createProductFn      func(context.Context, core.CreateProductPayload) (core.ProductItem, error)
	updateProductFn      func(context.Context, int64, core.UpdateProductPayload) (core.ProductItem, error)
	uploadProductMediaFn func(
		context.Context,
		core.UploadProductMediaPayload,
		io.Reader,
	) (core.ProductMedia, error)
}

func (s *productServiceStub) UploadProductMedia(
	ctx context.Context,
	payload core.UploadProductMediaPayload,
	body io.Reader,
) (core.ProductMedia, error) {
	if s.uploadProductMediaFn == nil {
		panic("unexpected call: UploadProductMedia")
	}

	return s.uploadProductMediaFn(ctx, payload, body)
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
		{
			ID:           1,
			Name:         "Keyboard",
			Price:        99,
			MainImageURL: "https://example.com/keyboard.jpg",
		},
		{
			ID:           2,
			Name:         "Mouse",
			Price:        49,
			MainImageURL: "https://example.com/mouse.jpg",
		},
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

		if got.Items[i].MainImageUrl != want.MainImageURL {
			t.Errorf(
				"item %d: expected main image URL %q, got %q",
				i,
				want.MainImageURL,
				got.Items[i].MainImageUrl,
			)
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

func TestProductServer_GetProductByID_WithMedia(t *testing.T) {
	expectedProduct := testProduct()

	expectedProduct.Media = []core.ProductMedia{
		{
			ID:               "media-1",
			ProductID:        42,
			MediaType:        core.MediaTypeImage,
			ObjectKey:        "products/42/images/front",
			OriginalFilename: "front.jpg",
			ContentType:      "image/jpeg",
			Size:             204800,
			Position:         0,
			URL:              "https://example.com/front.jpg",
		},
		{
			ID:               "media-2",
			ProductID:        42,
			MediaType:        core.MediaTypeImage,
			ObjectKey:        "products/42/images/back",
			OriginalFilename: "back.jpg",
			ContentType:      "image/jpeg",
			Size:             304800,
			Position:         1,
			URL:              "https://example.com/back.jpg",
		},
	}

	server := NewProductServer(&productServiceStub{
		getProductByIDFn: func(
			_ context.Context,
			id int64,
		) (core.ProductItem, error) {
			if id != 42 {
				t.Errorf("expected ID 42, got %d", id)
			}

			return expectedProduct, nil
		},
	})

	got, err := server.GetProductByID(
		context.Background(),
		&productpb.GetProductByIDRequest{Id: 42},
	)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if got == nil || got.Item == nil {
		t.Fatal("expected product response")
	}

	if len(got.Item.GetMedia()) != 2 {
		t.Fatalf(
			"expected 2 media items, got %d",
			len(got.Item.GetMedia()),
		)
	}

	first := got.Item.GetMedia()[0]

	if first.GetId() != "media-1" {
		t.Errorf("unexpected first media ID: %s", first.GetId())
	}

	if first.GetUrl() != "https://example.com/front.jpg" {
		t.Errorf("unexpected first media URL: %s", first.GetUrl())
	}

	if first.GetMediaType() != productpb.ProductMediaType_PRODUCT_MEDIA_TYPE_IMAGE {
		t.Errorf("unexpected first media type: %v", first.GetMediaType())
	}

	if first.GetPosition() != 0 {
		t.Errorf("expected position 0, got %d", first.GetPosition())
	}

	second := got.Item.GetMedia()[1]

	if second.GetId() != "media-2" {
		t.Errorf("unexpected second media ID: %s", second.GetId())
	}

	if second.GetUrl() != "https://example.com/back.jpg" {
		t.Errorf("unexpected second media URL: %s", second.GetUrl())
	}

	if second.GetPosition() != 1 {
		t.Errorf("expected position 1, got %d", second.GetPosition())
	}
}
