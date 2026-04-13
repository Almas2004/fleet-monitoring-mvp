package service

import (
	"bytes"
	"context"
	"encoding/json"
	"log"
	"net/http"
	"time"

	"fleet-monitor/backend/internal/config"
	"fleet-monitor/backend/internal/models"
	"fleet-monitor/backend/internal/repository"
	"fleet-monitor/backend/internal/ws"
)

type FleetService struct {
	cfg        config.Config
	repo       *repository.Repository
	hub        *ws.Hub
	httpClient *http.Client
}

func NewFleetService(cfg config.Config, repo *repository.Repository, hub *ws.Hub) *FleetService {
	return &FleetService{
		cfg:  cfg,
		repo: repo,
		hub:  hub,
		httpClient: &http.Client{
			Timeout: 5 * time.Second,
		},
	}
}

func (s *FleetService) SaveGPSPoint(ctx context.Context, point models.GPSPoint) error {
	if err := s.repo.UpsertGPSPoint(ctx, point); err != nil {
		return err
	}

	statuses, err := s.repo.ListVehicleStatus(ctx, s.cfg.VehicleOfflineAfter)
	if err != nil {
		return err
	}
	for _, item := range statuses {
		if item.VehicleID == point.VehicleID {
			s.hub.Broadcast(ws.Message{Type: "gps_update", Payload: item})
			break
		}
	}
	return nil
}

func (s *FleetService) SaveEvent(ctx context.Context, event models.Event) error {
	saved, isNew, err := s.repo.SaveOrGroupEvent(ctx, event, s.cfg.DedupWindow)
	if err != nil {
		return err
	}

	messageType := "event_updated"
	if isNew {
		messageType = "event_created"
	}
	s.hub.Broadcast(ws.Message{Type: messageType, Payload: saved})

	if isNew && saved.Severity == models.SeverityCritical {
		go s.sendCriticalWebhook(saved)
	}
	return nil
}

func (s *FleetService) Snapshot(ctx context.Context) (models.VehicleSnapshot, error) {
	vehicles, err := s.repo.ListVehicleStatus(ctx, s.cfg.VehicleOfflineAfter)
	if err != nil {
		return models.VehicleSnapshot{}, err
	}
	stats, err := s.repo.DashboardStats(ctx, s.cfg.VehicleOfflineAfter)
	if err != nil {
		return models.VehicleSnapshot{}, err
	}
	if vehicles == nil {
		vehicles = make([]models.VehicleStatus, 0)
	}
	return models.VehicleSnapshot{Vehicles: vehicles, Stats: stats}, nil
}

func (s *FleetService) VehicleDetails(ctx context.Context, vehicleID int64) (models.VehicleStatus, []models.Event, error) {
	vehicle, events, err := s.repo.GetVehicleDetails(ctx, vehicleID, s.cfg.VehicleOfflineAfter)
	if err != nil {
		return models.VehicleStatus{}, nil, err
	}
	if events == nil {
		events = make([]models.Event, 0)
	}
	return vehicle, events, nil
}

func (s *FleetService) ListEvents(ctx context.Context, filter models.EventFilter) ([]models.Event, error) {
	events, err := s.repo.ListEvents(ctx, filter)
	if err != nil {
		return nil, err
	}
	if events == nil {
		events = make([]models.Event, 0)
	}
	return events, nil
}

func (s *FleetService) DashboardStats(ctx context.Context) (models.DashboardStats, error) {
	return s.repo.DashboardStats(ctx, s.cfg.VehicleOfflineAfter)
}

func (s *FleetService) ExportEventsCSV(ctx context.Context, buffer *bytes.Buffer, filter models.EventFilter) error {
	return s.repo.ExportEventsCSV(ctx, buffer, filter)
}

func (s *FleetService) sendCriticalWebhook(event models.Event) {
	if s.cfg.WebhookURL == "" {
		log.Printf("critical webhook skipped: url is not configured, event_id=%d", event.ID)
		return
	}

	body, err := json.Marshal(event)
	if err != nil {
		log.Printf("critical webhook marshal: %v", err)
		return
	}

	req, err := http.NewRequest(http.MethodPost, s.cfg.WebhookURL, bytes.NewReader(body))
	if err != nil {
		log.Printf("critical webhook request: %v", err)
		return
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := s.httpClient.Do(req)
	if err != nil {
		log.Printf("critical webhook send: %v", err)
		return
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 300 {
		log.Printf("critical webhook returned status %d", resp.StatusCode)
	}
}
