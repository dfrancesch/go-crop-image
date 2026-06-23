package api_test

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/f2m/image-crop-api/internal/api"
	"github.com/f2m/image-crop-api/internal/crop"
)

type stubCropService struct {
	resp *crop.Response
	err  error
}

func (s *stubCropService) CropAndStore(_ context.Context, _ crop.Request) (*crop.Response, error) {
	return s.resp, s.err
}

func TestCropHandler_Success(t *testing.T) {
	handler := api.NewCropHandler(&stubCropService{
		resp: &crop.Response{CroppedImageURL: "https://storage.googleapis.com/bucket/crop-123.jpg"},
	}, nil)

	body := bytes.NewBufferString(`{"imageUrl":"https://example.com/a.jpg","x":1,"y":1,"width":10,"height":10}`)
	req := httptest.NewRequest(http.MethodPost, "/crop", body)
	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}

	var resp crop.Response
	if err := json.NewDecoder(rec.Body).Decode(&resp); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if resp.CroppedImageURL == "" {
		t.Fatal("expected croppedImageUrl in response")
	}
}
