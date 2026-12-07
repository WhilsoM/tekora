package product

import "time"

type GetProductsRequest struct {
	Limit  int32
	Offset int32
}

type GetProductsResponse struct {
	Items []ProductItemShort `json:"items"`
}

type GetProductByIDResponse struct {
	Item ProductItem `json:"item"`
}

type DeleteProductByIDResponse struct {
	IsSuccess bool   `json:"is_success"`
	Message   string `json:"message"`
}

type CreateProductRequest struct {
	Name     string `json:"name"`
	Price    int32  `json:"price"`
	Category string `json:"category"`
	Stock    int32  `json:"stock"`
}

type CreateProductResponse struct {
	Item ProductItem `json:"item"`
}

type UpdateProductByIDRequest struct {
	Name     *string `json:"name"`
	Price    *int32  `json:"price"`
	Category *string `json:"category"`
	Stock    *int32  `json:"stock"`
}

type UpdateProductByIDResponse struct {
	Item ProductItem `json:"item"`
}

type ProductItem struct {
	ID        int64     `json:"id"`
	Name      string    `json:"name"`
	Price     int32     `json:"price"`
	Category  string    `json:"category"`
	Stock     int32     `json:"stock"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`

	Media []ProductMediaItem `json:"media"`
}

type ProductItemShort struct {
	ID           int64  `json:"id"`
	Name         string `json:"name"`
	Price        int32  `json:"price"`
	MainImageURL string `json:"main_image_url"`
}

type UploadProductMediaResponse struct {
	MediaID   string `json:"media_id"`
	ObjectKey string `json:"object_key"`
}

type ProductMediaItem struct {
	ID               string `json:"id"`
	MediaType        string `json:"media_type"`
	URL              string `json:"url"`
	OriginalFilename string `json:"original_filename"`
	ContentType      string `json:"content_type"`
	Size             int64  `json:"size"`
	Position         int32  `json:"position"`
}
