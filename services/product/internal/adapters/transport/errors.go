package transport

import (
	"errors"

	"github.com/WhilsoM/tekora/services/product/internal/core"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func toGRPCError(err error) error {
	var validationErr *core.ValidationError

	switch {
	case errors.As(err, &validationErr):
		return status.Error(codes.InvalidArgument, err.Error())

	case errors.Is(err, core.ErrNoFieldsToUpdate):
		return status.Error(codes.InvalidArgument, err.Error())

	case errors.Is(err, core.ErrNotFoundProduct):
		return status.Error(codes.NotFound, err.Error())

	default:
		return status.Error(codes.Internal, "internal server error")
	}
}
