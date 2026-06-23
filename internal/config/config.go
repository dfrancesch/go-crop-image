package config

import (
	"fmt"
	"os"
)

type Config struct {
	Port       string
	GCSBucket  string
	GCSProject string
}

func Load() (*Config, error) {
	bucket := os.Getenv("GCS_BUCKET")
	if bucket == "" {
		return nil, fmt.Errorf("GCS_BUCKET environment variable is required")
	}

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	return &Config{
		Port:       port,
		GCSBucket:  bucket,
		GCSProject: os.Getenv("GCS_PROJECT"),
	}, nil
}
