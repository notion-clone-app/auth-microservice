package repository

import (
	"context"
	"database/sql"
	"errors"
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

func (r *SessionRepository) Rotate(ctx context.Context, currentID, userID, nextID string) (*session.Session, error) {
	const query = `
		WITH current_session AS (
			DELETE FROM sessions
			WHERE id = $1 AND user_id = $2 AND expires_at > NOW()
			RETURNING user_id, app_id, created_at, expires_at
		)
		INSERT INTO sessions (id, user_id, app_id, created_at, expires_at)
		SELECT $3, user_id, app_id, created_at, expires_at
		FROM current_session
		RETURNING id, user_id, app_id, created_at, expires_at`

	var model sessionModel
	if err := r.db.GetContext(ctx, &model, query, currentID, userID, nextID); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, session.ErrSessionNotFound
		}
		return nil, fmt.Errorf("rotate session: %w", err)
	}

	rotated, err := session.RestoreSession(
		model.ID, model.UserID, model.AppID, model.CreatedAt, model.ExpiresAt,
	)
	if err != nil {
		return nil, fmt.Errorf("restore rotated session: %w", err)
	}
	return rotated, nil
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
