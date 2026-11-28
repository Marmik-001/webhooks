// Package domain
package domain

import "context"

type User struct {
	Name         string `json:"name"`
	Username     string `json:"username"`
	Subscription string `json:"subscription"`
}

type UserRepository interface {
	GetUserByUsername(ctx context.Context, username string) (*User, error)
	CreateUser(ctx context.Context, username string, name string) error
	GetAllUsers(ctx context.Context) ([]*User, error)
}
