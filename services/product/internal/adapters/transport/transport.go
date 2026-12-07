package transport

import (
	"context"
	"io"

	productpb "github.com/WhilsoM/tekora/pkg/gen/product"
	"github.com/WhilsoM/tekora/services/product/internal/core"

	"google.golang.org/protobuf/types/known/timestamppb"
)

type productService interface {
	GetProducts(ctx context.Context) ([]core.ProductItemShort, error)
	GetProductByID(ctx context.Context, id int64) (core.ProductItem, error)
	DeleteProductByID(ctx context.Context, id int64) error
	CreateProduct(ctx context.Context, payload core.CreateProductPayload) (core.ProductItem, error)
	UpdateProductByID(ctx context.Context, id int64, payload core.UpdateProductPayload) (core.ProductItem, error)
	UploadProductMedia(
		ctx context.Context,
		payload core.UploadProductMediaPayload,
		body io.Reader,
	) (core.ProductMedia, error)
}

type productServer struct {
	productpb.UnimplementedProductServiceServer

	svc productService
}

func NewProductServer(svc productService) *productServer {
	return &productServer{
		svc: svc,
	}
}

func (s *productServer) GetProducts(ctx context.Context, req *productpb.GetProductsRequest) (*productpb.GetProductsResponse, error) {
	_ = &productpb.GetProductsRequest{
		Limit:  req.GetLimit(),
		Offset: req.GetOffset(),
	}

	products, err := s.svc.GetProducts(ctx)
	if err != nil {
		return nil, toGRPCError(err)
	}

	res := make([]*productpb.ProductItemShort, len(products))

	for i, v := range products {
		res[i] = &productpb.ProductItemShort{
			Id:           v.ID,
			Name:         v.Name,
			Price:        v.Price,
			MainImageUrl: v.MainImageURL,
		}
	}

	return &productpb.GetProductsResponse{
		Items: res,
	}, nil
}

func (s *productServer) GetProductByID(ctx context.Context, req *productpb.GetProductByIDRequest) (*productpb.GetProductByIDResponse, error) {
	_ = &productpb.GetProductByIDRequest{}

	product, err := s.svc.GetProductByID(ctx, req.GetId())
	if err != nil {
		return nil, toGRPCError(err)
	}

	media := make(
		[]*productpb.ProductMediaItem,
		0,
		len(product.Media),
	)

	for _, item := range product.Media {
		media = append(media, &productpb.ProductMediaItem{
			Id:               item.ID,
			MediaType:        toProtoMediaType(item.MediaType),
			Url:              item.URL,
			OriginalFilename: item.OriginalFilename,
			ContentType:      item.ContentType,
			Size:             item.Size,
			Position:         int32(item.Position),
		})
	}

	return &productpb.GetProductByIDResponse{
		Item: &productpb.ProductItem{
			Id:        product.ID,
			Name:      product.Name,
			Price:     product.Price,
			Category:  product.Category,
			Stock:     product.Stock,
			CreatedAt: timestamppb.New(product.CreatedAt),
			UpdatedAt: timestamppb.New(product.UpdatedAt),

			Media: media,
		},
	}, nil
}

func (s *productServer) DeleteProductByID(ctx context.Context, req *productpb.DeleteProductByIDRequest) (*productpb.DeleteProductByIDResponse, error) {
	if err := s.svc.DeleteProductByID(ctx, req.GetId()); err != nil {
		return nil, toGRPCError(err)
	}

	return &productpb.DeleteProductByIDResponse{
		IsSuccess: true,
		Message:   "successfully deleted",
	}, nil
}

func (s *productServer) CreateProduct(ctx context.Context, req *productpb.CreateProductRequest) (*productpb.CreateProductResponse, error) {
	product, err := s.svc.CreateProduct(ctx, core.CreateProductPayload{
		Name:     req.Name,
		Price:    req.Price,
		Category: req.Category,
		Stock:    req.Stock,
	})
	if err != nil {
		return nil, toGRPCError(err)
	}

	return &productpb.CreateProductResponse{
		Item: &productpb.ProductItem{
			Id:        product.ID,
			Name:      product.Name,
			Price:     product.Price,
			Category:  product.Category,
			Stock:     product.Stock,
			CreatedAt: timestamppb.New(product.CreatedAt),
			UpdatedAt: timestamppb.New(product.UpdatedAt),
		},
	}, nil
}

func (s *productServer) UpdateProductByID(ctx context.Context, req *productpb.UpdateProductByIDRequest) (*productpb.UpdateProductByIDResponse, error) {
	payload := core.UpdateProductPayload{
		Name:     req.Name,
		Price:    req.Price,
		Category: req.Category,
		Stock:    req.Stock,
	}

	product, err := s.svc.UpdateProductByID(ctx, req.GetId(), payload)
	if err != nil {
		return nil, toGRPCError(err)
	}

	return &productpb.UpdateProductByIDResponse{
		Item: &productpb.ProductItem{
			Id:        product.ID,
			Name:      product.Name,
			Price:     product.Price,
			Category:  product.Category,
			Stock:     product.Stock,
			CreatedAt: timestamppb.New(product.CreatedAt),
			UpdatedAt: timestamppb.New(product.UpdatedAt),
		},
	}, nil
}

func toProtoMediaType(
	mediaType core.MediaType,
) productpb.ProductMediaType {
	switch mediaType {
	case core.MediaTypeImage:
		return productpb.ProductMediaType_PRODUCT_MEDIA_TYPE_IMAGE

	case core.MediaTypeVideo:
		return productpb.ProductMediaType_PRODUCT_MEDIA_TYPE_VIDEO

	default:
		return productpb.ProductMediaType_PRODUCT_MEDIA_TYPE_UNSPECIFIED
	}
}
