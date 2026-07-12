package migration

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"embed"
	"encoding/hex"
	"errors"
	"fmt"
	"io/fs"
	"log/slog"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"

	"github.com/jmoiron/sqlx"
)

//go:embed sql/required/*.sql sql/optional/*.sql
var migrationFiles embed.FS

type Set string

const (
	Required Set = "required"
	Optional Set = "optional"
	All      Set = "all"
)

const advisoryLockID int64 = 7_821_904_551

var filenamePattern = regexp.MustCompile(`^(\d+)_([a-z0-9_]+)\.sql$`)

type Runner struct {
	db  *sqlx.DB
	log *slog.Logger
}

type fileMigration struct {
	set      Set
	version  int64
	name     string
	filename string
	sql      string
	checksum string
}

func New(db *sqlx.DB, log *slog.Logger) *Runner {
	return &Runner{db: db, log: log}
}

func (r *Runner) Up(ctx context.Context, set Set) error {
	sets, err := selectedSets(set)
	if err != nil {
		return err
	}

	migrations, err := loadMigrations(sets)
	if err != nil {
		return err
	}

	tx, err := r.db.BeginTxx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin migration transaction: %w", err)
	}
	defer tx.Rollback()

	if _, err := tx.ExecContext(ctx, `SELECT pg_advisory_xact_lock($1)`, advisoryLockID); err != nil {
		return fmt.Errorf("acquire migration lock: %w", err)
	}

	if _, err := tx.ExecContext(ctx, `
		CREATE TABLE IF NOT EXISTS schema_migrations (
			migration_set TEXT NOT NULL,
			version BIGINT NOT NULL,
			name TEXT NOT NULL,
			checksum TEXT NOT NULL,
			applied_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
			PRIMARY KEY (migration_set, version)
		)`); err != nil {
		return fmt.Errorf("create schema_migrations table: %w", err)
	}

	for _, m := range migrations {
		var appliedChecksum string
		err := tx.GetContext(ctx, &appliedChecksum, `
			SELECT checksum
			FROM schema_migrations
			WHERE migration_set = $1 AND version = $2`, m.set, m.version)

		switch {
		case err == nil:
			if appliedChecksum != m.checksum {
				return fmt.Errorf("migration %s was changed after it was applied", m.filename)
			}
			continue
		case !errors.Is(err, sql.ErrNoRows):
			return fmt.Errorf("check migration %s: %w", m.filename, err)
		}

		r.log.Info("applying migration",
			slog.String("set", string(m.set)),
			slog.Int64("version", m.version),
			slog.String("name", m.name),
		)

		if _, err := tx.ExecContext(ctx, m.sql); err != nil {
			return fmt.Errorf("apply migration %s: %w", m.filename, err)
		}

		if _, err := tx.ExecContext(ctx, `
			INSERT INTO schema_migrations (migration_set, version, name, checksum)
			VALUES ($1, $2, $3, $4)`, m.set, m.version, m.name, m.checksum); err != nil {
			return fmt.Errorf("record migration %s: %w", m.filename, err)
		}
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit migrations: %w", err)
	}

	return nil
}

func selectedSets(set Set) ([]Set, error) {
	switch set {
	case Required:
		return []Set{Required}, nil
	case Optional:
		return []Set{Optional}, nil
	case All:
		return []Set{Required, Optional}, nil
	default:
		return nil, fmt.Errorf("unknown migration set %q", set)
	}
}

func loadMigrations(sets []Set) ([]fileMigration, error) {
	var migrations []fileMigration

	for _, set := range sets {
		directory := filepath.ToSlash(filepath.Join("sql", string(set)))
		entries, err := fs.ReadDir(migrationFiles, directory)
		if err != nil {
			return nil, fmt.Errorf("read %s migrations: %w", set, err)
		}

		for _, entry := range entries {
			if entry.IsDir() {
				continue
			}

			matches := filenamePattern.FindStringSubmatch(entry.Name())
			if matches == nil {
				return nil, fmt.Errorf("invalid migration filename %q", entry.Name())
			}

			version, err := strconv.ParseInt(matches[1], 10, 64)
			if err != nil {
				return nil, fmt.Errorf("parse migration version %q: %w", entry.Name(), err)
			}

			filename := filepath.ToSlash(filepath.Join(directory, entry.Name()))
			contents, err := migrationFiles.ReadFile(filename)
			if err != nil {
				return nil, fmt.Errorf("read migration %q: %w", filename, err)
			}

			sum := sha256.Sum256(contents)
			migrations = append(migrations, fileMigration{
				set:      set,
				version:  version,
				name:     strings.TrimSuffix(matches[2], "_"),
				filename: filename,
				sql:      string(contents),
				checksum: hex.EncodeToString(sum[:]),
			})
		}
	}

	sort.Slice(migrations, func(i, j int) bool {
		if migrations[i].set == migrations[j].set {
			return migrations[i].version < migrations[j].version
		}
		return setOrder(migrations[i].set) < setOrder(migrations[j].set)
	})

	for i := 1; i < len(migrations); i++ {
		if migrations[i-1].set == migrations[i].set && migrations[i-1].version == migrations[i].version {
			return nil, fmt.Errorf("duplicate %s migration version %d", migrations[i].set, migrations[i].version)
		}
	}

	return migrations, nil
}

func setOrder(set Set) int {
	if set == Required {
		return 0
	}
	return 1
}
