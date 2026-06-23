package crop

import (
	"context"
	"fmt"

	"github.com/f2m/image-crop-api/internal/image"
	"github.com/f2m/image-crop-api/internal/storage"
)

type CropService interface {
	CropAndStore(ctx context.Context, req Request) (*Response, error)
}

type Service struct {
	downloader image.Downloader
	cropper    image.Cropper
	storage    storage.Storage
}

func NewService(downloader image.Downloader, cropper image.Cropper, store storage.Storage) *Service {
	return &Service{
		downloader: downloader,
		cropper:    cropper,
		storage:    store,
	}
}

func (s *Service) CropAndStore(ctx context.Context, req Request) (*Response, error) {
	if req.ImageURL == "" {
		return nil, fmt.Errorf("imageUrl is required")
	}

	data, _, err := s.downloader.Download(ctx, req.ImageURL)
	if err != nil {
		return nil, fmt.Errorf("download image: %w", err)
	}

	cropped, contentType, err := s.cropper.Crop(data, image.CropParams{
		X:      req.X,
		Y:      req.Y,
		Width:  req.Width,
		Height: req.Height,
	})
	if err != nil {
		return nil, fmt.Errorf("crop image: %w", err)
	}

	publicURL, err := s.storage.Upload(ctx, cropped, contentType)
	if err != nil {
		return nil, fmt.Errorf("upload image: %w", err)
	}

	return &Response{CroppedImageURL: publicURL}, nil
}
