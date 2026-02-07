package main

import (
	"amneziawg-api/internal/api"
	"amneziawg-api/internal/database"
	"amneziawg-api/internal/storage/postgres"
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"time"
)

func main() {
	ctx := context.Background()
	if err := run(ctx); err != nil {
		fmt.Fprintf(os.Stderr, "%s\n", err)
		os.Exit(1)
	}
}

func run(ctx context.Context) error {
	ctx, cancel := signal.NotifyContext(ctx, os.Interrupt)
	defer cancel()

	pool, err := database.Connect(ctx, "postgresql://admin:password@localhost:5432/amnezia-panel")
	if err != nil {
		return err
	}
	defer pool.Close()

	clientStorage := postgres.NewClientStorage(pool)

	srv := api.NewServer(clientStorage)
	httpServer := &http.Server{
		Addr:    ":8080",
		Handler: srv,
	}

	serverErrors := make(chan error, 1)

	go func() {
		log.Printf("listening on %s\n", httpServer.Addr)
		serverErrors <- httpServer.ListenAndServe()
	}()

	select {
	case err := <-serverErrors:
		return fmt.Errorf("server failed to start: %w", err)

	case <-ctx.Done():
		log.Printf("Shutting down...")
		shutdownCtx := context.Background()
		shutdownCtx, cancel := context.WithTimeout(shutdownCtx, 10*time.Second)
		defer cancel()
		if err := httpServer.Shutdown(shutdownCtx); err != nil {
			return fmt.Errorf("error shutting down http server: %s\n", err)
		}
	}

	return nil
}
