package database

import (
	"context"
	"fmt"
	"log/slog"

	_ "github.com/lib/pq"

	"github.com/jmoiron/sqlx"
)

type DB struct {
	DB *sqlx.DB
}

func NewDatabase(ctx context.Context, dns string, log *slog.Logger) (*sqlx.DB, error) {
	op := "database.New"
	db, err := sqlx.ConnectContext(ctx, "postgres", dns)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	log.Info("database connected", slog.String("dns", dns))
	return db, nil
}

func (d *DB) Close() error {
	return d.DB.Close()
}
