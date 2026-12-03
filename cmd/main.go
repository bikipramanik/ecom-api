package main

import (
	"context"
	"log/slog"
	"os"

	"github.com/bikipramanik/ecom-api/internal/env"
	"github.com/jackc/pgx/v5"
)

// main is the entry point of the backend (just like main() in Flutter's main.dart).
func main() {
	// ctx carries deadlines/cancellation signals down to the database and other calls.
	ctx := context.Background()

	// Build app settings: listen on port 8080, and read DB connection string from env (with a local fallback).
	cfg := config{
		addr: ":8080",
		db: dbconfig{
			dsn: env.GetString("GOOSE_DBSTRING", "host=localhost user=postgres password=postgres dbname=ecom sslmode=disable"),
		},
	}

	// Set up structured JSON logging to the terminal.
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	slog.SetDefault(logger)

	// Open a connection to PostgreSQL using the DSN (Data Source Name).
	conn, err := pgx.Connect(ctx, cfg.db.dsn)
	if err != nil {
		// If the database is unreachable on startup, stop immediately.
		panic(err)
	}

	// "defer" ensures conn.Close(ctx) runs automatically when main() exits (like finally{} in Dart).
	defer conn.Close(ctx)

	logger.Info("connected to database", "dsn", cfg.db.dsn)

	// Create the application container holding config and the live DB connection.
	api := application{
		config: cfg,
		db:     conn,
	}

	// api.mount() builds the router/endpoints; api.run(...) starts the HTTP server on :8080.
	if err := api.run(api.mount()); err != nil {
		// log.Printf("Server has failed to start ,error: %s", err)
		slog.Error("Server failed to start", "error", err)
		os.Exit(1)
	}

}
