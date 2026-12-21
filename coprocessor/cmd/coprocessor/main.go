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

	"github.com/pescarcena/apollo-router-field-encryption/coprocessor/internal/adapters/auth"
	"github.com/pescarcena/apollo-router-field-encryption/coprocessor/internal/adapters/cache"
	"github.com/pescarcena/apollo-router-field-encryption/coprocessor/internal/adapters/crypto"
	appHTTP "github.com/pescarcena/apollo-router-field-encryption/coprocessor/internal/adapters/http"
	"github.com/pescarcena/apollo-router-field-encryption/coprocessor/internal/adapters/keyvault"
	"github.com/pescarcena/apollo-router-field-encryption/coprocessor/internal/config"
	"github.com/pescarcena/apollo-router-field-encryption/coprocessor/internal/core/services"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	_ "go.uber.org/automaxprocs/maxprocs"
)

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo}))
	slog.SetDefault(logger)

	cfg := config.LoadConfig()
	logger.Info("Starting Field-Level Encryption Coprocessor",
		"port", cfg.Port,
		"metricsPort", cfg.MetricsPort,
		"keyProvider", cfg.KeyProvider,
		"vaultAddr", cfg.VaultAddr,
		"redisAddr", cfg.RedisAddr,
	)

	// 1. Initialize Adapters
	keyProvider, err := keyvault.NewKeyProviderFactory(cfg)
	if err != nil {
		logger.Error("Failed to initialize KeyProvider", "error", err)
		os.Exit(1)
	}
	defer keyProvider.Close()

	cryptoEngine := crypto.NewCryptoEngine()
	redisCache := cache.NewRedisCacheStore(cfg.RedisAddr, cfg.RedisPassword, cfg.RedisDB, cfg.RedisTLS, cfg.RedisTLSSkipVerify)
	defer redisCache.Close()

	// 2. Initialize Domain Services
	encryptionSvc := services.NewEncryptionService(keyProvider, cryptoEngine, redisCache)
	defer encryptionSvc.Close()
	cacheSvc := services.NewCacheService(redisCache, keyProvider, cryptoEngine)
	jwtValidator := auth.NewJWTValidator(cfg.JWKSURL, cfg.JWTIssuer, cfg.JWKSPollInterval)
	coprocessorSvc := services.NewCoprocessorService(encryptionSvc, cacheSvc, jwtValidator, cfg.DefaultAppCode, logger)

	// 3. Initialize HTTP Handlers
	handler := appHTTP.NewHandler(coprocessorSvc, keyProvider, logger, cfg.DefaultAppCode)

	mainMux := http.NewServeMux()
	mainMux.HandleFunc("POST /", handler.HandleCoprocessor)
	mainMux.HandleFunc("GET /health", handler.HandleHealth)
	mainMux.HandleFunc("GET /ready", handler.HandleReady)
	mainMux.HandleFunc("GET /crypto/public-key", handler.HandlePublicKey)
	mainMux.Handle("GET /metrics", promhttp.Handler())

	mainServer := &http.Server{
		Addr:              ":" + cfg.Port,
		Handler:           mainMux,
		ReadHeaderTimeout: 2 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      10 * time.Second,
		IdleTimeout:       120 * time.Second,
		MaxHeaderBytes:    1 << 20, // 1 MB
	}

	// 4. Metrics & Diagnostics Server on dedicated TCP port (9091)
	metricsMux := http.NewServeMux()
	metricsMux.Handle("GET /metrics", promhttp.Handler())
	metricsMux.HandleFunc("GET /health", handler.HandleHealth)
	metricsMux.HandleFunc("GET /ready", handler.HandleReady)
	metricsServer := &http.Server{
		Addr:              ":" + cfg.MetricsPort,
		Handler:           metricsMux,
		ReadHeaderTimeout: 2 * time.Second,
		ReadTimeout:       5 * time.Second,
		WriteTimeout:      5 * time.Second,
		IdleTimeout:       30 * time.Second,
	}

	go func() {
		logger.Info("Coprocessor HTTP Server listening", "address", mainServer.Addr)
		if err := mainServer.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			logger.Error("Main HTTP server failed", "error", err)
		}
	}()

	go func() {
		logger.Info("Coprocessor Metrics Server listening", "address", metricsServer.Addr)
		if err := metricsServer.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			logger.Error("Metrics HTTP server failed", "error", err)
		}
	}()

	// 5. Graceful shutdown
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	logger.Info("Shutting down Coprocessor...")
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	_ = mainServer.Shutdown(ctx)
	_ = metricsServer.Shutdown(ctx)
	logger.Info("Coprocessor stopped gracefully")
}

