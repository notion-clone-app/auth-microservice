package repository

import (
	"context"
	"fmt"

	"github.com/jmoiron/sqlx"
	"github.com/notion-clone-app/auth-microservice/internal/domain/session"
	domain "github.com/notion-clone-app/auth-microservice/internal/domain/user"
)

type RegistrationRepository struct {
	db *sqlx.DB
}

func NewRegistrationRepository(db *sqlx.DB) *RegistrationRepository {
	return &RegistrationRepository{db: db}
}

func (r *RegistrationRepository) EmailExists(ctx context.Context, email string) (bool, error) {
	var exists bool
	if err := r.db.GetContext(ctx, &exists, `SELECT EXISTS(SELECT 1 FROM users WHERE email = $1)`, email); err != nil {
		return false, fmt.Errorf("check user existence: %w", err)
	}
	return exists, nil
}

func (r *RegistrationRepository) Save(ctx context.Context, u *domain.User, s *session.Session) error {
	tx, err := r.db.BeginTxx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin registration transaction: %w", err)
	}
	defer tx.Rollback()

	_, err = tx.NamedExecContext(ctx, `
		INSERT INTO users (id, email, firstname, lastname, password, created_at)
		VALUES (:id, :email, :firstname, :lastname, :password, :created_at)`, userModel{
		ID: u.ID(), Email: u.Email().String(), Firstname: u.Firstname(), Lastname: u.Lastname(),
		Password: u.PasswordHash(), CreatedAt: u.CreatedAt(),
	})
	if err != nil {
		return fmt.Errorf("insert user: %w", err)
	}

	_, err = tx.NamedExecContext(ctx, `
		INSERT INTO sessions (id, user_id, app_id, created_at, expires_at)
		VALUES (:id, :user_id, :app_id, :created_at, :expires_at)`, sessionModel{
		ID: s.ID(), UserID: s.UserID(), AppID: s.AppID(), CreatedAt: s.CreatedAt(), ExpiresAt: s.ExpiresAt(),
	})
	if err != nil {
		return fmt.Errorf("insert session: %w", err)
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit registration transaction: %w", err)
	}
	return nil
}
