package psql

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/WhilsoM/tekora/services/user/internal/core"
	userdb "github.com/WhilsoM/tekora/services/user/internal/db"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

type userRepository struct {
	queries userdb.Querier
}

func NewUserRepository(queries userdb.Querier) *userRepository {
	return &userRepository{
		queries: queries,
	}
}

func (repo *userRepository) GetUserByPhone(
	ctx context.Context,
	phone string,
) (core.User, error) {
	user, err := repo.queries.GetUserByPhone(ctx, phone)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return core.User{}, core.ErrUserNotFound
		}

		return core.User{}, fmt.Errorf("get user by phone: %w", err)
	}

	return mapUser(
		user.ID,
		user.PhoneNumber,
		user.FullName,
		user.Address,
		user.CreatedAt,
	), nil
}

func (repo *userRepository) CreateUser(
	ctx context.Context,
	payload core.CreateUserPayload,
) (core.User, error) {
	user, err := repo.queries.CreateUser(
		ctx,
		userdb.CreateUserParams{
			PhoneNumber: payload.PhoneNumber,
			FullName:    payload.FullName,
		},
	)
	if err != nil {
		if isPhoneAlreadyTaken(err) {
			return core.User{}, core.ErrPhoneAlreadyTaken
		}

		return core.User{}, fmt.Errorf("create user: %w", err)
	}

	return mapUser(
		user.ID,
		user.PhoneNumber,
		user.FullName,
		user.Address,
		user.CreatedAt,
	), nil
}

func (repo *userRepository) GetUserByID(
	ctx context.Context,
	id int64,
) (core.User, error) {
	user, err := repo.queries.GetUserByID(ctx, id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return core.User{}, core.ErrUserNotFound
		}

		return core.User{}, fmt.Errorf("get user by id: %w", err)
	}

	return mapUser(
		user.ID,
		user.PhoneNumber,
		user.FullName,
		user.Address,
		user.CreatedAt,
	), nil
}

func (repo *userRepository) UpdateUserByID(
	ctx context.Context,
	id int64,
	payload core.UpdateUserPayload,
) (core.User, error) {
	user, err := repo.queries.UpdateUserByID(
		ctx,
		userdb.UpdateUserByIDParams{
			ID:          id,
			PhoneNumber: payload.PhoneNumber,
			FullName:    payload.FullName,
			Address:     payload.Address,
		},
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return core.User{}, core.ErrUserNotFound
		}

		if isPhoneAlreadyTaken(err) {
			return core.User{}, core.ErrPhoneAlreadyTaken
		}

		return core.User{}, fmt.Errorf("update user by id: %w", err)
	}

	return mapUser(
		user.ID,
		user.PhoneNumber,
		user.FullName,
		user.Address,
		user.CreatedAt,
	), nil
}

func (repo *userRepository) DeleteUser(
	ctx context.Context,
	id int64,
) (bool, error) {
	affected, err := repo.queries.DeleteUser(ctx, id)
	if err != nil {
		return false, fmt.Errorf("delete user: %w", err)
	}

	if affected == 0 {
		return false, core.ErrUserNotFound
	}

	return true, nil
}

func mapUser(
	id int64,
	phoneNumber string,
	fullName string,
	address *string,
	createdAt time.Time,
) core.User {
	var userAddress string

	if address != nil {
		userAddress = *address
	}

	return core.User{
		ID:          id,
		PhoneNumber: phoneNumber,
		FullName:    fullName,
		Address:     &userAddress,
		CreatedAt:   createdAt,
	}
}

func isPhoneAlreadyTaken(err error) bool {
	var pgErr *pgconn.PgError

	return errors.As(err, &pgErr) &&
		pgErr.Code == "23505" &&
		pgErr.ConstraintName == "users_phone_number_key"
}
