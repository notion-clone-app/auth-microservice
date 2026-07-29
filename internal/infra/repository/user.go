package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/jmoiron/sqlx"
	domain "github.com/notion-clone-app/auth-microservice/internal/domain/user"
)

type userRepo struct {
	db *sqlx.DB
}

func NewUserRepository(db *sqlx.DB) *userRepo {
	return &userRepo{db: db}
}

type userModel struct {
	ID        string    `db:"id"`
	Email     string    `db:"email"`
	Firstname string    `db:"firstname"`
	Lastname  string    `db:"lastname"`
	Password  string    `db:"password"`
	CreatedAt time.Time `db:"created_at"`
	UpdatedAt time.Time `db:"updated_at"`
}

func (r *userRepo) Save(ctx context.Context, u *domain.User) error {
	const query = `
		INSERT INTO users (id, email, firstname, lastname, password, created_at)
		VALUES (:id, :email, :firstname, :lastname, :password, :created_at)`

	model := userModel{
		ID:        u.ID(),
		Email:     u.Email().String(),
		Firstname: u.Firstname(),
		Lastname:  u.Lastname(),
		Password:  u.PasswordHash(),
		CreatedAt: u.CreatedAt(),
	}

	_, err := r.db.NamedExecContext(ctx, query, model)
	if err != nil {
		return err
	}
	return nil
}

func (r *userRepo) GetByEmail(ctx context.Context, email string) (*domain.User, error) {
	return r.get(ctx, "email = $1", email)
}

func (r *userRepo) GetByID(ctx context.Context, id string) (*domain.User, error) {
	return r.get(ctx, "id = $1", id)
}

func (r *userRepo) get(ctx context.Context, predicate string, value string) (*domain.User, error) {
	var model userModel
	err := r.db.GetContext(ctx, &model, `
		SELECT id, email, firstname, lastname, password, created_at, COALESCE(updated_at, created_at) AS updated_at
		FROM users
		WHERE `+predicate, value)

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}

	user, err := domain.RestoreUser(
		model.ID, model.Email, model.Firstname, model.Lastname, model.Password, model.CreatedAt, model.UpdatedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("restore user: %w", err)
	}
	return user, nil
}

var ErrNotFound = errors.New("not found")
