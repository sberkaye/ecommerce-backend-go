package user

import "errors"

var (
	ErrNotFound     = errors.New("User not found")
	ErrNameRequired = errors.New("User name is required")
)

type User struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

type CreateUserRequest struct {
	Name string `json:"name"`
}
