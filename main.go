package main

import (
	"context"
	"fmt"
	"log"

	"github.com/Pak3n/order-service/internal/app/config"
	rhealth "github.com/Pak3n/order-service/internal/app/handler/http/health"
	rprocessor "github.com/Pak3n/order-service/internal/app/processor/http"
	rcpostgres "github.com/Pak3n/order-service/internal/app/repository/conn/postgres"
)

func main() {
	if err := run(); err != nil {
		log.Fatalf("Application failed: %v", err)
	}
}

func run() error {
	config.Load()
	cfg := config.Root

	dbClient, err := rcpostgres.NewClient(context.Background(), cfg.Repository.Postgres)
	if err != nil {
		return fmt.Errorf("failed to connect to PostgreSQL: %w", err)
	}
	defer func() {
		if err := dbClient.Close(); err != nil {
			log.Printf("Failed to close DB: %v", err)
		}
	}()
	log.Printf("PostgreSQL connection established")

	hHealth := rhealth.NewHandler()

	httpProc := rprocessor.NewHTTP(hHealth, cfg.Processor.WebServer)

	if err := httpProc.Serve(); err != nil {
		return fmt.Errorf("failed to start HTTP server: %w", err)
	}

	return nil
}
