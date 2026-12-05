package handler

import (
	"crypto/rand"
	"cspractical-4/internal/domain"
	"cspractical-4/internal/repository"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
)

type DeviceHandler struct {
	repo repository.DeviceRepository
}

func NewDeviceHandler(repo repository.DeviceRepository) *DeviceHandler {
	return &DeviceHandler{
		repo: repo,
	}
}

func (h *DeviceHandler) GetAll(w http.ResponseWriter, r *http.Request) {
	devices := h.repo.GetAll()

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)

	json.NewEncoder(w).Encode(devices)
}

func (h *DeviceHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")

	device, exists := h.repo.GetByID(id)

	if !exists {
		http.Error(w, "Device not found", http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)

	json.NewEncoder(w).Encode(device)
}

func (h *DeviceHandler) Create(w http.ResponseWriter, r *http.Request) {
	var device domain.Device

	if err := json.NewDecoder(r.Body).Decode(&device); err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	if device.Name == "" || device.IPAddress == "" || device.Type == "" {
		http.Error(w, "Required fields are missing", http.StatusBadRequest)
		return
	}

	idBytes := make([]byte, 16)

	if _, err := rand.Read(idBytes); err != nil {
		http.Error(w, "Failed to generate ID", http.StatusInternalServerError)
		return
	}

	device.ID = hex.EncodeToString(idBytes)
	device.UpdatedAt = time.Now()

	if err := h.repo.Create(device); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)

	json.NewEncoder(w).Encode(device)
}
