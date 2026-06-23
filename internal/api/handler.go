package api

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"

	"github.com/f2m/image-crop-api/internal/crop"
)

type CropHandler struct {
	service crop.CropService
	logger  *slog.Logger
}

func NewCropHandler(service crop.CropService, logger *slog.Logger) *CropHandler {
	if logger == nil {
		logger = slog.Default()
	}
	return &CropHandler{service: service, logger: logger}
}

func (h *CropHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}

	var req crop.Request
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON body")
		return
	}

	resp, err := h.service.CropAndStore(r.Context(), req)
	if err != nil {
		h.logger.Error("crop request failed", "error", err)
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(resp)
}

func writeError(w http.ResponseWriter, status int, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(map[string]string{"error": message})
}

type healthHandler struct{}

func (healthHandler) ServeHTTP(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
}

func NewRouter(cropHandler *CropHandler) http.Handler {
	mux := http.NewServeMux()
	mux.Handle("/crop", cropHandler)
	mux.Handle("/health", healthHandler{})
	return mux
}

var ErrInvalidRequest = errors.New("invalid request")
