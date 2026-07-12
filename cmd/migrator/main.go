package main

import (
	"context"
	"flag"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/notion-clone-app/auth-microservice/internal/config"
	"github.com/notion-clone-app/auth-microservice/internal/infra/database"
	"github.com/notion-clone-app/auth-microservice/internal/infra/migration"
)

func main() {
	set := flag.String("set", string(migration.Required), "migration set: required, optional, or all")
	timeout := flag.Duration("timeout", 2*time.Minute, "overall migration timeout")

	cfg := config.MustLoad()
	log := slog.New(slog.NewTextHandler(os.Stdout, nil))

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	ctx, cancel := context.WithTimeout(ctx, *timeout)
	defer cancel()

	db, err := database.NewDatabase(ctx, cfg.Database.DSN(), log)
	if err != nil {
		log.Error("failed to connect to database", slog.Any("error", err))
		os.Exit(1)
	}
	defer db.Close()

	if err := migration.New(db, log).Up(ctx, migration.Set(*set)); err != nil {
		log.Error("migration failed", slog.Any("error", err))
		os.Exit(1)
	}

	log.Info("migrations completed", slog.String("set", *set))
}
