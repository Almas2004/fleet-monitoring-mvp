package httpapi

import (
	"net/http"

	"fleet-monitor/backend/internal/httpapi/handlers"
	"fleet-monitor/backend/internal/service"
	"fleet-monitor/backend/internal/ws"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/cors"
)

func NewRouter(fleetService *service.FleetService, hub *ws.Hub) http.Handler {
	r := chi.NewRouter()
	r.Use(cors.Handler(cors.Options{
		AllowedOrigins: []string{"*"},
		AllowedMethods: []string{"GET", "POST", "OPTIONS"},
		AllowedHeaders: []string{"Accept", "Content-Type"},
	}))

	handler := handlers.New(fleetService, hub)

	r.Get("/api/health", handler.Health)
	r.Get("/api/snapshot", handler.Snapshot)
	r.Get("/api/dashboard/stats", handler.DashboardStats)
	r.Get("/api/vehicles/{id}", handler.VehicleDetails)
	r.Get("/api/events", handler.ListEvents)
	r.Get("/api/events/export.csv", handler.ExportEventsCSV)
	r.Get("/ws", handler.WebSocket)

	return r
}
