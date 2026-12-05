package repository

import (
	"cspractical-4/internal/domain"
	"errors"
	"sync"
)

type DeviceRepository interface {
	GetAll() []domain.Device
	GetByID(id string) (domain.Device, bool)
	Create(device domain.Device) error
}

type MemoryDeviceRepository struct {
	mu      sync.RWMutex
	storage map[string]domain.Device
}

func NewMemoryDeviceRepository() *MemoryDeviceRepository {
	return &MemoryDeviceRepository{
		storage: make(map[string]domain.Device),
	}
}

func (r *MemoryDeviceRepository) GetAll() []domain.Device {
	r.mu.RLock()
	defer r.mu.RUnlock()

	devices := make([]domain.Device, 0)

	for _, device := range r.storage {
		devices = append(devices, device)
	}

	return devices
}

func (r *MemoryDeviceRepository) GetByID(id string) (domain.Device, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	device, exists := r.storage[id]
	return device, exists
}

func (r *MemoryDeviceRepository) Create(device domain.Device) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if _, exists := r.storage[device.ID]; exists {
		return errors.New("device already exists")
	}

	r.storage[device.ID] = device
	return nil
}
