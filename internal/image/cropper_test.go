package image_test

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
	"testing"

	imgpkg "github.com/f2m/image-crop-api/internal/image"
)

func TestDefaultCropper_Crop(t *testing.T) {
	source := image.NewRGBA(image.Rect(0, 0, 4, 4))
	for y := 0; y < 4; y++ {
		for x := 0; x < 4; x++ {
			source.Set(x, y, color.RGBA{R: uint8(x * 50), G: uint8(y * 50), B: 100, A: 255})
		}
	}

	var buf bytes.Buffer
	if err := png.Encode(&buf, source); err != nil {
		t.Fatalf("encode source image: %v", err)
	}

	cropper := imgpkg.NewDefaultCropper()
	cropped, contentType, err := cropper.Crop(buf.Bytes(), imgpkg.CropParams{
		X: 1, Y: 1, Width: 2, Height: 2,
	})
	if err != nil {
		t.Fatalf("crop image: %v", err)
	}

	if contentType != "image/png" {
		t.Fatalf("expected image/png, got %s", contentType)
	}

	decoded, err := png.Decode(bytes.NewReader(cropped))
	if err != nil {
		t.Fatalf("decode cropped image: %v", err)
	}

	bounds := decoded.Bounds()
	if bounds.Dx() != 2 || bounds.Dy() != 2 {
		t.Fatalf("expected 2x2 crop, got %dx%d", bounds.Dx(), bounds.Dy())
	}
}

func TestDefaultCropper_InvalidBounds(t *testing.T) {
	source := image.NewRGBA(image.Rect(0, 0, 2, 2))
	var buf bytes.Buffer
	if err := png.Encode(&buf, source); err != nil {
		t.Fatalf("encode source image: %v", err)
	}

	cropper := imgpkg.NewDefaultCropper()
	_, _, err := cropper.Crop(buf.Bytes(), imgpkg.CropParams{
		X: 0, Y: 0, Width: 3, Height: 2,
	})
	if err == nil {
		t.Fatal("expected error for out-of-bounds crop")
	}
}
