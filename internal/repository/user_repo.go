package repository

import (
	"context"

	"github.com/Marmik-001/webhooks/internal/domain"
	"github.com/jackc/pgx/v5/pgxpool"
)

type PostgresUserRepo struct {
	db *pgxpool.Pool
}

type UserRepository interface {
	GetUserByUsername(ctx context.Context, username string) (*domain.User, error)
	CreateUser(ctx context.Context, username string, name string) error
	GetAllUsers(ctx context.Context) ([]*domain.User, error)
}

func NewUserRepository(db *pgxpool.Pool) UserRepository {
	return &PostgresUserRepo{db: db}
}

func (r *PostgresUserRepo) GetUserByUsername(ctx context.Context, username string) (*domain.User, error) {

	return &domain.User{}, nil
}

func (r *PostgresUserRepo) CreateUser(ctx context.Context, username string, name string) error {

	return nil
}

func (r *PostgresUserRepo) GetAllUsers(ctx context.Context) ([]*domain.User, error) {

	return []*domain.User{&domain.User{}}, nil

}
