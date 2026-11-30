package transport

import (
	"context"
	"log/slog"

	userpb "github.com/WhilsoM/tekora/pkg/gen/user"
	"github.com/WhilsoM/tekora/services/user/internal/core"

	"google.golang.org/protobuf/types/known/timestamppb"
)

type userService interface {
	CreateUser(context.Context, core.CreateUserPayload) (core.User, error)
	GetUserByID(context.Context, int64) (core.User, error)
	UpdateUserByID(context.Context, int64, core.UpdateUserPayload) (core.User, error)
	DeleteUser(context.Context, int64) (bool, error)
}

type userServer struct {
	userpb.UnimplementedUserServiceServer

	svc userService
}

func NewUserServer(svc userService) *userServer {
	return &userServer{
		svc: svc,
	}
}

func (server *userServer) RegisterUser(ctx context.Context, req *userpb.RegisterUserRequest) (*userpb.RegisterUserResponse, error) {
	payload := core.CreateUserPayload{
		PhoneNumber: req.GetPhoneNumber(),
		FullName:    req.GetFullName(),
	}

	user, err := server.svc.CreateUser(ctx, payload)
	if err != nil {
		return nil, toGRPCError(err)
	}

	return &userpb.RegisterUserResponse{
		Id:          user.ID,
		PhoneNumber: user.PhoneNumber,
		FullName:    user.FullName,
		CreatedAt:   timestamppb.New(user.CreatedAt),
	}, nil
}

func (server *userServer) LoginUser(ctx context.Context, req *userpb.LoginUserRequest) (*userpb.LoginUserResponse, error) {
	payload := core.User{
		FullName:    req.GetFullName(),
		PhoneNumber: req.GetPhoneNumber(),
	}

	_ = payload

	return &userpb.LoginUserResponse{}, nil
}

func (server *userServer) GetUserByID(ctx context.Context, req *userpb.GetUserByIDRequest) (*userpb.GetUserByIDResponse, error) {
	user, err := server.svc.GetUserByID(ctx, req.GetId())
	if err != nil {
		slog.Warn("failed to get user by id", "error", err)
		return nil, toGRPCError(err)
	}

	return &userpb.GetUserByIDResponse{
		Id:          user.ID,
		PhoneNumber: user.PhoneNumber,
		FullName:    user.FullName,
		Address:     user.Address,
		CreatedAt:   timestamppb.New(user.CreatedAt),
	}, nil
}

func (server *userServer) UpdateUserByID(ctx context.Context, req *userpb.UpdateUserByIDRequest) (*userpb.UpdateUserByIDResponse, error) {
	payload := core.UpdateUserPayload{
		PhoneNumber: req.PhoneNumber,
		FullName:    req.FullName,
		Address:     req.Address,
	}

	updatedUser, err := server.svc.UpdateUserByID(ctx, req.Id, payload)
	if err != nil {
		return nil, toGRPCError(err)
	}

	return &userpb.UpdateUserByIDResponse{
		Id:          updatedUser.ID,
		FullName:    updatedUser.FullName,
		PhoneNumber: updatedUser.PhoneNumber,
		Address:     updatedUser.Address,
		CreatedAt:   timestamppb.New(updatedUser.CreatedAt),
	}, nil
}

func (server *userServer) DeleteUser(ctx context.Context, req *userpb.DeleteUserRequest) (*userpb.DeleteUserResponse, error) {
	isSuccess, err := server.svc.DeleteUser(ctx, req.Id)
	if err != nil {
		slog.Warn("delete user has an error", "error", err, "is_success", isSuccess)

		return nil, toGRPCError(err)
	}

	return &userpb.DeleteUserResponse{
		Message:   "user deleted successfuly",
		IsSuccess: isSuccess,
	}, nil
}
