package main

import (
	"context"
	"log"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/qdat-codes/go-service/internal/delivery/http/router"
	"github.com/qdat-codes/go-service/internal/infrastructure/config"
	"github.com/qdat-codes/go-service/internal/infrastructure/database/mongdb"
)

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	// load configuration in loader.go
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("Failed to load configuration: %v", err)
	}

	// validate configuration environment variables in validate.go
	if err := cfg.Validate(); err != nil {
		log.Fatalf("Invalid configuration: %v", err)
	}

	// initialize mongdodb
	startupCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	mongodb, err := mongdb.New(startupCtx, cfg.MongoDB)
	if err != nil {
		return err
	}

	// disconnect mongodb when application stops
	defer func() {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()

		if err := mongodb.Disconnect(ctx); err != nil {
			log.Printf("Failed to disconnect from MongoDB: %v", err)
		}
	}()

	// initialize Gin route
	appRouter := router.NewRouter(gin.New())

	// Initialize HTTP server
	server := &http.Server{
		Addr:    ":" + cfg.Server.Port,
		Handler: appRouter,
	}

	log.Printf("Starting WH Go Backend in port %s", cfg.Server.Port)

	// Start HTTP Server
	if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatalf("Failed to start server: %v", err)
	}

	return nil
}
