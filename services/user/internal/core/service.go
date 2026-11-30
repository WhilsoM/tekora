package core

import (
	"context"
	"fmt"
)

type userRepository interface {
	GetUserByPhone(context.Context, string) (User, error)
	CreateUser(context.Context, CreateUserPayload) (User, error)
	GetUserByID(context.Context, int64) (User, error)
	UpdateUserByID(context.Context, int64, UpdateUserPayload) (User, error)
	DeleteUser(context.Context, int64) (bool, error)
}

type userService struct {
	repo userRepository
}

func NewUserService(repo userRepository) *userService {
	return &userService{
		repo: repo,
	}
}

func (s *userService) CreateUser(
	ctx context.Context,
	payload CreateUserPayload,
) (User, error) {
	if err := validateCreateUser(&payload); err != nil {
		return User{}, err
	}

	user, err := s.repo.CreateUser(ctx, payload)
	if err != nil {
		return User{}, fmt.Errorf("create user: %w", err)
	}

	return user, nil
}

func (s *userService) GetUserByID(
	ctx context.Context,
	id int64,
) (User, error) {
	if id <= 0 {
		return User{}, &ValidationError{
			Field:   "id",
			Message: "must be greater than zero",
		}
	}

	user, err := s.repo.GetUserByID(ctx, id)
	if err != nil {
		return User{}, fmt.Errorf("get user by id: %w", err)
	}

	return user, nil
}

func (s *userService) UpdateUserByID(
	ctx context.Context,
	id int64,
	payload UpdateUserPayload,
) (User, error) {
	if id <= 0 {
		return User{}, &ValidationError{
			Field:   "id",
			Message: "must be greater than zero",
		}
	}

	payload, err := validateUpdateUser(payload)
	if err != nil {
		return User{}, err
	}

	user, err := s.repo.UpdateUserByID(ctx, id, payload)
	if err != nil {
		return User{}, fmt.Errorf("update user: %w", err)
	}

	return user, nil
}

func (s *userService) DeleteUser(
	ctx context.Context,
	id int64,
) (bool, error) {
	if id <= 0 {
		return false, &ValidationError{
			Field:   "id",
			Message: "must be greater than zero",
		}
	}

	deleted, err := s.repo.DeleteUser(ctx, id)
	if err != nil {
		return false, fmt.Errorf("delete user: %w", err)
	}

	return deleted, nil
}
