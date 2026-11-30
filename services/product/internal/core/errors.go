package core

import (
	"errors"
	"fmt"
)

var (
	ErrNotFoundProduct  = errors.New("product not found")
	ErrNoFieldsToUpdate = errors.New("no fields to update")
)

type ValidationError struct {
	Field   string
	Message string
}

func (e *ValidationError) Error() string {
	return fmt.Sprintf("%s: %s", e.Field, e.Message)
}
