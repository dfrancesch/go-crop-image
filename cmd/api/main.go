package main

import (
	"context"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/f2m/image-crop-api/internal/api"
	"github.com/f2m/image-crop-api/internal/config"
	"github.com/f2m/image-crop-api/internal/crop"
	"github.com/f2m/image-crop-api/internal/image"
	"github.com/f2m/image-crop-api/internal/storage"
)

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))

	cfg, err := config.Load()
	if err != nil {
		logger.Error("failed to load config", "error", err)
		os.Exit(1)
	}

	ctx := context.Background()

	gcs, err := storage.NewGCSStorage(ctx, cfg.GCSBucket)
	if err != nil {
		logger.Error("failed to initialize gcs storage", "error", err)
		os.Exit(1)
	}
	defer gcs.Close()

	service := crop.NewService(
		image.NewHTTPDownloader(nil),
		image.NewDefaultCropper(),
		gcs,
	)

	handler := api.NewCropHandler(service, logger)
	router := api.NewRouter(handler)

	server := &http.Server{
		Addr:         ":" + cfg.Port,
		Handler:      router,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 30 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	go func() {
		logger.Info("server starting", "port", cfg.Port)
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logger.Error("server failed", "error", err)
			os.Exit(1)
		}
	}()

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)
	<-stop

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := server.Shutdown(shutdownCtx); err != nil {
		logger.Error("server shutdown failed", "error", err)
	}
	logger.Info("server stopped")
}
