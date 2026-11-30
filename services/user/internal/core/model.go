package core

import "time"

type CreateUserPayload struct {
	PhoneNumber string
	FullName    string
}

type UpdateUserPayload struct {
	PhoneNumber *string
	FullName    *string
	Address     *string
}

type User struct {
	ID          int64
	PhoneNumber string
	FullName    string
	Address     *string
	CreatedAt   time.Time
}
