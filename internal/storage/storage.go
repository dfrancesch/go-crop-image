package storage

import "context"

type Storage interface {
	Upload(ctx context.Context, data []byte, contentType string) (publicURL string, err error)
}
