package transport

import (
	"context"
	"errors"

	"github.com/WhilsoM/tekora/services/user/internal/core"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func toGRPCError(err error) error {
	if err == nil {
		return nil
	}

	var validationErr *core.ValidationError

	switch {
	case errors.As(err, &validationErr):
		return status.Error(codes.InvalidArgument, err.Error())

	case errors.Is(err, core.ErrNoFieldsToUpdate):
		return status.Error(codes.InvalidArgument, err.Error())

	case errors.Is(err, core.ErrUserNotFound):
		return status.Error(codes.NotFound, err.Error())

	case errors.Is(err, core.ErrPhoneAlreadyTaken):
		return status.Error(codes.AlreadyExists, err.Error())

	case errors.Is(err, context.Canceled):
		return status.Error(codes.Canceled, "request canceled")

	case errors.Is(err, context.DeadlineExceeded):
		return status.Error(codes.DeadlineExceeded, "request deadline exceeded")

	default:
		return status.Error(codes.Internal, "internal server error")
	}
}
