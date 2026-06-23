package image

import (
	"bytes"
	"fmt"
	"image"
	"image/draw"
	_ "image/gif"
	"image/jpeg"
	"image/png"
	"strings"
)

type CropParams struct {
	X      int
	Y      int
	Width  int
	Height int
}

type Cropper interface {
	Crop(data []byte, params CropParams) ([]byte, string, error)
}

type DefaultCropper struct{}

func NewDefaultCropper() *DefaultCropper {
	return &DefaultCropper{}
}

func (c *DefaultCropper) Crop(data []byte, params CropParams) ([]byte, string, error) {
	if err := validateCropParams(params); err != nil {
		return nil, "", err
	}

	img, format, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		return nil, "", fmt.Errorf("decode image: %w", err)
	}

	cropped, err := cropImage(img, params)
	if err != nil {
		return nil, "", err
	}

	outputFormat := normalizeFormat(format)
	encoded, contentType, err := encodeImage(cropped, outputFormat)
	if err != nil {
		return nil, "", err
	}

	return encoded, contentType, nil
}

func validateCropParams(params CropParams) error {
	if params.X < 0 || params.Y < 0 || params.Width <= 0 || params.Height <= 0 {
		return fmt.Errorf("invalid crop coordinates")
	}
	return nil
}

func cropImage(img image.Image, params CropParams) (image.Image, error) {
	bounds := img.Bounds()
	if params.X+params.Width > bounds.Dx() || params.Y+params.Height > bounds.Dy() {
		return nil, fmt.Errorf("crop region exceeds image bounds")
	}

	rect := image.Rect(0, 0, params.Width, params.Height)
	cropped := image.NewRGBA(rect)
	srcPoint := image.Point{X: bounds.Min.X + params.X, Y: bounds.Min.Y + params.Y}
	draw.Draw(cropped, rect, img, srcPoint, draw.Src)

	return cropped, nil
}

func normalizeFormat(format string) string {
	switch strings.ToLower(format) {
	case "png":
		return "png"
	default:
		return "jpeg"
	}
}

func encodeImage(img image.Image, format string) ([]byte, string, error) {
	var buf bytes.Buffer

	switch format {
	case "png":
		if err := png.Encode(&buf, img); err != nil {
			return nil, "", fmt.Errorf("encode png: %w", err)
		}
		return buf.Bytes(), "image/png", nil
	default:
		if err := jpeg.Encode(&buf, img, &jpeg.Options{Quality: 90}); err != nil {
			return nil, "", fmt.Errorf("encode jpeg: %w", err)
		}
		return buf.Bytes(), "image/jpeg", nil
	}
}
