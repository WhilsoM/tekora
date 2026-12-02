package core

import (
	"time"
)

type CreateProductPayload struct {
	Name     string
	Price    int32
	Category string
	Stock    int32
}

type ProductItem struct {
	ID        int64
	Name      string
	Price     int32
	Category  string
	Stock     int32
	CreatedAt time.Time
	UpdatedAt time.Time
}

type ProductItemShort struct {
	ID    int64
	Name  string
	Price int32
}

type UpdateProductPayload struct {
	Name     *string
	Price    *int32
	Category *string
	Stock    *int32
}

type MediaType string

const (
	MediaTypeImage MediaType = "image"
	MediaTypeVideo MediaType = "video"
)

type ProductMedia struct {
	ID               string
	ProductID        int64
	MediaType        MediaType
	ObjectKey        string
	OriginalFilename string
	ContentType      string
	Size             int64
	Position         int16
	CreatedAt        time.Time
}
