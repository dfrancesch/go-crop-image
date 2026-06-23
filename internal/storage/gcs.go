package storage

import (
	"context"
	"fmt"
	"path"
	"strings"

	"cloud.google.com/go/storage"
	"github.com/google/uuid"
)

type GCSStorage struct {
	client *storage.Client
	bucket string
}

func NewGCSStorage(ctx context.Context, bucket string) (*GCSStorage, error) {
	client, err := storage.NewClient(ctx)
	if err != nil {
		return nil, fmt.Errorf("create gcs client: %w", err)
	}

	return &GCSStorage{
		client: client,
		bucket: bucket,
	}, nil
}

func (s *GCSStorage) Upload(ctx context.Context, data []byte, contentType string) (string, error) {
	ext := extensionForContentType(contentType)
	objectName := fmt.Sprintf("crop-%s%s", uuid.NewString(), ext)

	writer := s.client.Bucket(s.bucket).Object(objectName).NewWriter(ctx)
	writer.ContentType = contentType
	// Public read is configured at bucket level via IAM (allUsers: objectViewer).

	if _, err := writer.Write(data); err != nil {
		_ = writer.Close()
		return "", fmt.Errorf("write object to gcs: %w", err)
	}

	if err := writer.Close(); err != nil {
		return "", fmt.Errorf("close gcs writer: %w", err)
	}

	publicURL := fmt.Sprintf("https://storage.googleapis.com/%s/%s", s.bucket, objectName)
	return publicURL, nil
}

func (s *GCSStorage) Close() error {
	return s.client.Close()
}

func extensionForContentType(contentType string) string {
	switch strings.ToLower(contentType) {
	case "image/png":
		return ".png"
	default:
		return ".jpg"
	}
}

func ObjectNameFromURL(publicURL, bucket string) string {
	prefix := fmt.Sprintf("https://storage.googleapis.com/%s/", bucket)
	return strings.TrimPrefix(publicURL, prefix)
}

func PublicURL(bucket, objectName string) string {
	return fmt.Sprintf("https://storage.googleapis.com/%s/%s", bucket, path.Base(objectName))
}
