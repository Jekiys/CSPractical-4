package main

import (
	"cspractical-4/internal/handler"
	"cspractical-4/internal/repository"
	"log"
	"net/http"

	"github.com/go-chi/chi/v5"
)

func main() {
	repo := repository.NewMemoryDeviceRepository()
	deviceHandler := handler.NewDeviceHandler(repo)

	r := chi.NewRouter()

	r.Route("/api/v1/devices", func(r chi.Router) {
		r.Get("/", deviceHandler.GetAll)
		r.Post("/", deviceHandler.Create)
		r.Get("/{id}", deviceHandler.GetByID)
	})

	log.Println("Device Registry API")
	log.Println("HTTP server started on port 8080")

	log.Fatal(http.ListenAndServe(":8080", r))
}
