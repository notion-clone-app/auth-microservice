package repository

import (
	"context"
	"fmt"
	"time"

	"github.com/jmoiron/sqlx"
	"github.com/notion-clone-app/auth-microservice/internal/domain/session"
)

type sessionModel struct {
	ID        string    `db:"id"`
	UserID    string    `db:"user_id"`
	AppID     string    `db:"app_id"`
	CreatedAt time.Time `db:"created_at"`
	ExpiresAt time.Time `db:"expires_at"`
}

type SessionRepository struct {
	db *sqlx.DB
}

func NewSessionRepository(db *sqlx.DB) *SessionRepository {
	return &SessionRepository{db: db}
}

func (r *SessionRepository) Save(ctx context.Context, s *session.Session) error {
	const query = `
		INSERT INTO sessions (id, user_id, app_id, created_at, expires_at)
		VALUES (:id, :user_id, :app_id, :created_at, :expires_at)
		ON CONFLICT (id) DO UPDATE 
		SET expires_at = EXCLUDED.expires_at`

	model := sessionModel{
		ID:        s.ID(),
		UserID:    s.UserID(),
		AppID:     s.AppID(),
		CreatedAt: s.CreatedAt(),
		ExpiresAt: s.ExpiresAt(),
	}

	_, err := r.db.NamedExecContext(ctx, query, model)
	if err != nil {
		return fmt.Errorf("failed to save session into database: %w", err)
	}

	return nil
}

func (r *SessionRepository) Delete(ctx context.Context, sessionId string) error {
	const query = `DELETE FROM sessions WHERE id = $1`

	_, err := r.db.ExecContext(ctx, query, sessionId)
	if err != nil {
		return fmt.Errorf("failed to delete session from database: %w", err)
	}

	return nil
}
