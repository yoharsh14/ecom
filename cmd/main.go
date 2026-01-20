package main

import (
	"context"
	"log"
	"log/slog"
	"os"

	"github.com/jackc/pgx/v5"
	"github.com/yoharsh14/ecom/internal/env"
)

func main() {
	ctx :=context.Background()
	
	cfg := config{
		addr: ":8082",
		db: dbConfig{dsn: env.GetString("GOOSE_DBSTRING","postgresql://postgres:postgres@localhost:5432/ecom?sslmode=disable")},
	}


	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))

	slog.SetDefault(logger)


	conn, err := pgx.Connect(ctx, cfg.db.dsn)
	if err != nil {
		log.Panic("Error in connecting with database",err)
		os.Exit(1)
	}
	defer conn.Close(ctx)

	logger.Info("Connected with database","dsn",cfg.db.dsn)

	api := application{
		config: cfg,
	}

	if err := api.run(api.mount()); err != nil {
		slog.Error("server failed to start", "error", err)
		os.Exit(1)
	}

}
