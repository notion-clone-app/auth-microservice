package repository

import (
	"context"
	"sync"

	"github.com/jmoiron/sqlx"
	domain "github.com/notion-clone-app/auth-microservice/internal/domain/user"
)

type userRepo struct {
	db *sqlx.DB
	mu sync.Mutex
}

func NewUserRepository(db *sqlx.DB) *userRepo {
	return &userRepo{db: db}
}

func (r *userRepo) Save(ctx context.Context, u *domain.User) error {
	return nil
}
