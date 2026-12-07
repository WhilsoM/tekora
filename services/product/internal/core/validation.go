package core

import (
	"io"
	"strings"
	"unicode/utf8"
)

func validateText(
	field string,
	value string,
	maxLength int,
) (string, error) {
	value = strings.TrimSpace(value)

	if value == "" {
		return "", &ValidationError{
			Field:   field,
			Message: "is required",
		}
	}

	if utf8.RuneCountInString(value) > maxLength {
		return "", &ValidationError{
			Field:   field,
			Message: "is too long",
		}
	}

	return value, nil
}

func validateCreateProduct(
	payload *CreateProductPayload,
) error {
	name, err := validateText("name", payload.Name, 300)
	if err != nil {
		return err
	}

	category, err := validateText("category", payload.Category, 100)
	if err != nil {
		return err
	}

	if payload.Price < 0 {
		return &ValidationError{
			Field:   "price",
			Message: "must be greater than or equal to zero",
		}
	}

	if payload.Stock < 0 {
		return &ValidationError{
			Field:   "stock",
			Message: "must be greater than or equal to zero",
		}
	}

	payload.Name = name
	payload.Category = category

	return nil
}

func validateUpdateProduct(
	payload UpdateProductPayload,
) (UpdateProductPayload, error) {
	if payload.Name == nil &&
		payload.Price == nil &&
		payload.Category == nil &&
		payload.Stock == nil {
		return payload, ErrNoFieldsToUpdate
	}

	if payload.Name != nil {
		name, err := validateText("name", *payload.Name, 300)
		if err != nil {
			return payload, err
		}

		payload.Name = &name
	}

	if payload.Category != nil {
		category, err := validateText("category", *payload.Category, 100)
		if err != nil {
			return payload, err
		}

		payload.Category = &category
	}

	if payload.Price != nil && *payload.Price < 0 {
		return payload, &ValidationError{
			Field:   "price",
			Message: "must be greater than or equal to zero",
		}
	}

	if payload.Stock != nil && *payload.Stock < 0 {
		return payload, &ValidationError{
			Field:   "stock",
			Message: "must be greater than or equal to zero",
		}
	}

	return payload, nil
}

func validateUploadProductMedia(
	payload UploadProductMediaPayload,
	body io.Reader,
) (UploadProductMediaPayload, error) {
	if payload.ProductID <= 0 {
		return UploadProductMediaPayload{}, &ValidationError{
			Field:   "product_id",
			Message: "must be greater than zero",
		}
	}

	if payload.Size <= 0 {
		return UploadProductMediaPayload{}, &ValidationError{
			Field:   "size",
			Message: "must be greater than zero",
		}
	}

	if payload.Position < 0 {
		return UploadProductMediaPayload{}, &ValidationError{
			Field:   "position",
			Message: "must be greater than or equal to zero",
		}
	}

	payload.OriginalFilename = strings.TrimSpace(
		payload.OriginalFilename,
	)

	payload.ContentType = strings.TrimSpace(
		payload.ContentType,
	)

	if payload.OriginalFilename == "" {
		return UploadProductMediaPayload{}, &ValidationError{
			Field:   "original_filename",
			Message: "is required",
		}
	}

	if payload.ContentType == "" {
		return UploadProductMediaPayload{}, &ValidationError{
			Field:   "content_type",
			Message: "is required",
		}
	}

	if body == nil {
		return UploadProductMediaPayload{}, &ValidationError{
			Field:   "body",
			Message: "body field is required",
		}
	}

	return payload, nil
}
