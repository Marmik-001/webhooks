package repository

import (
	"github.com/jackc/pgx/v5/pgxpool"
)

type PostgresUserRepos struct {
	db *pgxpool.Pool
}
