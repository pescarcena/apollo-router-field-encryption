package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/pescarcena/apollo-router-field-encryption/subgraph/internal/coprocessor"
	"github.com/pescarcena/apollo-router-field-encryption/subgraph/internal/handler"
	"github.com/pescarcena/apollo-router-field-encryption/subgraph/internal/repository"
)

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
		Level: slog.LevelInfo,
	}))

	port := getEnv("PORT", "4001")
	dbURL := getEnv("DATABASE_URL", "postgres://demo_app:demo-secure-2024@postgres.apollo-system.svc.cluster.local:5432/demo_banking?sslmode=disable")
	coprocURL := getEnv("COPROCESSOR_URL", "http://apollo-router.apollo-system.svc.cluster.local:8081")

	// 1. Initialize PostgreSQL repository
	repo, err := repository.NewPostgresRepository(dbURL, logger)
	if err != nil {
		logger.Error("Failed to initialize database repository", "error", err)
		os.Exit(1)
	}
	defer repo.Close()

	// 2. Load GraphQL Schema SDL
	sdlBytes, err := os.ReadFile("schema.graphql")
	if err != nil {
		logger.Error("Failed to load schema.graphql", "error", err)
		os.Exit(1)
	}
	sdlContent := string(sdlBytes)

	// 3. Initialize Coprocessor Client
	var coprocClient coprocessor.Client
	if getEnv("COPROCESSOR_ENABLED", "true") == "true" {
		coprocClient = coprocessor.NewHTTPClient(coprocURL)
		logger.Info("Subgraph-level Coprocessor enabled", "url", coprocURL)
	}

	// 4. Wire Handlers & Routes
	gqlHandler := handler.NewGraphQLHandler(repo, coprocClient, sdlContent, logger)
	healthHandler := handler.NewHealthHandler(repo)

	mux := http.NewServeMux()
	mux.Handle("/", gqlHandler)
	mux.Handle("/graphql", gqlHandler)
	mux.Handle("/health", healthHandler)
	mux.Handle("/ready", healthHandler)

	server := &http.Server{
		Addr:         ":" + port,
		Handler:      mux,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	// 5. Start Server & Handle Graceful Shutdown
	go func() {
		logger.Info("Starting GraphQL Subgraph service", "port", port, "coprocessor", coprocURL)
		if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			logger.Error("Server encountered fatal error", "error", err)
			os.Exit(1)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	logger.Info("Shutting down GraphQL Subgraph gracefully...")
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := server.Shutdown(ctx); err != nil {
		logger.Error("Server forced to shutdown", "error", err)
	}
	logger.Info("Subgraph service stopped cleanly")
}

func getEnv(key, defaultVal string) string {
	if val := os.Getenv(key); val != "" {
		return val
	}
	return defaultVal
}
