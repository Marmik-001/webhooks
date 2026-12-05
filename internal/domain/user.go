// Package domain
package domain

import (
	"context"
	"time"
)

type User struct {
	Name         string
	Username     string
	PasswordHash string
	Subscription string
	CreatedAt    time.Time
	UpdatedAt    time.Time
}

type UserRepository interface {
	GetUserByUsername(ctx context.Context, username string) (*User, error)
	CreateUser(ctx context.Context, username string, name string) error
	GetAllUsers(ctx context.Context) ([]*User, error)
}

type UserResponse struct {
	Name         string    `json:"name"`
	Username     string    `json:"username"`
	Subscription string    `json:"subscription"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

func (u *User) ToResponse() *UserResponse {
	return &UserResponse{
		Name:         u.Name,
		Username:     u.Username,
		Subscription: u.Subscription,
		CreatedAt:    u.CreatedAt,
		UpdatedAt:    u.UpdatedAt,
	}
}
