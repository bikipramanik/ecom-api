package main

import (
	"log/slog"
	"os"
)

func main() {

	cfg := config{
		addr: ":8080",
		db:   dbconfig{},
	}

	api := application{
		config: cfg,
	}

	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))

	slog.SetDefault(logger)

	if err := api.run(api.mount()); err != nil {
		// log.Printf("Server has failed to start ,error: %s", err)
		slog.Error("Server failed to start", "error", err)
		os.Exit(1)
	}

}
