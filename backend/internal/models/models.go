package models

import "time"

type EventType string
type Severity string

const (
	EventDrowsiness       EventType = "DROWSINESS"
	EventSpeeding         EventType = "SPEEDING"
	EventHarshBraking     EventType = "HARSH_BRAKING"
	EventCollisionWarning EventType = "COLLISION_WARNING"
)

const (
	SeverityLow      Severity = "LOW"
	SeverityMedium   Severity = "MEDIUM"
	SeverityCritical Severity = "CRITICAL"
)

type Vehicle struct {
	ID          int64     `json:"id"`
	DeviceID    string    `json:"device_id"`
	DriverName  string    `json:"driver_name"`
	PlateNumber string    `json:"plate_number"`
	CreatedAt   time.Time `json:"created_at"`
}

type GPSPoint struct {
	VehicleID  int64     `json:"vehicle_id"`
	Latitude   float64   `json:"latitude"`
	Longitude  float64   `json:"longitude"`
	SpeedKPH   float64   `json:"speed_kph"`
	Course     float64   `json:"course"`
	RecordedAt time.Time `json:"recorded_at"`
}

type VehicleStatus struct {
	VehicleID     int64      `json:"vehicle_id"`
	DeviceID      string     `json:"device_id"`
	DriverName    string     `json:"driver_name"`
	PlateNumber   string     `json:"plate_number"`
	Latitude      float64    `json:"latitude"`
	Longitude     float64    `json:"longitude"`
	SpeedKPH      float64    `json:"speed_kph"`
	Course        float64    `json:"course"`
	LastGPSAt     time.Time  `json:"last_gps_at"`
	LastEventType *EventType `json:"last_event_type,omitempty"`
	LastEventAt   *time.Time `json:"last_event_at,omitempty"`
	Online        bool       `json:"online"`
}

type Event struct {
	ID          int64     `json:"id"`
	VehicleID   int64     `json:"vehicle_id"`
	DeviceID    string    `json:"device_id"`
	DriverName  string    `json:"driver_name"`
	PlateNumber string    `json:"plate_number"`
	Type        EventType `json:"type"`
	Severity    Severity  `json:"severity"`
	Latitude    float64   `json:"latitude"`
	Longitude   float64   `json:"longitude"`
	StartedAt   time.Time `json:"started_at"`
	LastSeenAt  time.Time `json:"last_seen_at"`
	Occurrences int       `json:"occurrences"`
}

type EventFilter struct {
	VehicleID *int64
	Type      *EventType
	Severity  *Severity
	From      *time.Time
	To        *time.Time
	Search    string
	Limit     int
	Offset    int
}

type DashboardStats struct {
	OnlineVehicles  int `json:"online_vehicles"`
	OfflineVehicles int `json:"offline_vehicles"`
	EventsLastHour  int `json:"events_last_hour"`
	EventsLastDay   int `json:"events_last_day"`
}

type VehicleSnapshot struct {
	Vehicles []VehicleStatus `json:"vehicles"`
	Stats    DashboardStats  `json:"stats"`
}
