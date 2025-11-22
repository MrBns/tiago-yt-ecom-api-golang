package main

import (
	"context"
	"log/slog"
	"os"

	"github.com/jackc/pgx/v5"
	"github.com/mrbns/ecom-api-course/internal/env"
)

func main() {

	ctx := context.Background()

	//Logger
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	slog.SetDefault(logger)

	config := config{
		address: "0.0.0.0:8080",
		db: dbConfig{
			dsn: env.GetString("GOOSE_DB_STRING", "host=localhost user=bns password=4q%%S2N	dbname=ecom sslmode=disable"),
		},
	}

	// Database here
	conn, err := pgx.Connect(ctx, config.db.dsn)
	if err != nil {
		panic(err)
	}
	defer conn.Close(ctx)
	logger.Info("connected to database", "dsn", config.db.dsn)

	api := application{
		config: config,
		db:     conn,
	}

	if err := api.run(api.mount()); err != nil {
		slog.Error("server has failed to start.", "error", err)
		os.Exit(1)
	}

}
