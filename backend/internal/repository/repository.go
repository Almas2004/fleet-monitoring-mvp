package repository

import (
	"context"
	"encoding/csv"
	"fmt"
	"io"
	"strings"
	"time"

	"fleet-monitor/backend/internal/models"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Repository struct {
	pool *pgxpool.Pool
}

func New(pool *pgxpool.Pool) *Repository {
	return &Repository{pool: pool}
}

func (r *Repository) SeedVehicles(ctx context.Context, vehicles []models.Vehicle) error {
	for _, vehicle := range vehicles {
		_, err := r.pool.Exec(ctx, `
			INSERT INTO vehicles (device_id, driver_name, plate_number)
			VALUES ($1, $2, $3)
			ON CONFLICT (device_id) DO NOTHING
		`, vehicle.DeviceID, vehicle.DriverName, vehicle.PlateNumber)
		if err != nil {
			return err
		}
	}
	return nil
}

func (r *Repository) ListVehicles(ctx context.Context) ([]models.Vehicle, error) {
	vehicles := make([]models.Vehicle, 0)
	rows, err := r.pool.Query(ctx, `
		SELECT id, device_id, driver_name, plate_number, created_at
		FROM vehicles
		ORDER BY id
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		var item models.Vehicle
		if err := rows.Scan(&item.ID, &item.DeviceID, &item.DriverName, &item.PlateNumber, &item.CreatedAt); err != nil {
			return nil, err
		}
		vehicles = append(vehicles, item)
	}
	return vehicles, rows.Err()
}

func (r *Repository) UpsertGPSPoint(ctx context.Context, point models.GPSPoint) error {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	if _, err := tx.Exec(ctx, `
		INSERT INTO gps_points (vehicle_id, latitude, longitude, speed_kph, course, recorded_at)
		VALUES ($1, $2, $3, $4, $5, $6)
	`, point.VehicleID, point.Latitude, point.Longitude, point.SpeedKPH, point.Course, point.RecordedAt); err != nil {
		return err
	}

	if _, err := tx.Exec(ctx, `
		INSERT INTO vehicle_status (
			vehicle_id, latitude, longitude, speed_kph, course, last_gps_at, updated_at
		) VALUES ($1, $2, $3, $4, $5, $6, NOW())
		ON CONFLICT (vehicle_id) DO UPDATE SET
			latitude = EXCLUDED.latitude,
			longitude = EXCLUDED.longitude,
			speed_kph = EXCLUDED.speed_kph,
			course = EXCLUDED.course,
			last_gps_at = EXCLUDED.last_gps_at,
			updated_at = NOW()
	`, point.VehicleID, point.Latitude, point.Longitude, point.SpeedKPH, point.Course, point.RecordedAt); err != nil {
		return err
	}

	return tx.Commit(ctx)
}

func (r *Repository) SaveOrGroupEvent(ctx context.Context, event models.Event, window time.Duration) (models.Event, bool, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return models.Event{}, false, err
	}
	defer tx.Rollback(ctx)

	var existing models.Event
	err = tx.QueryRow(ctx, `
		SELECT e.id, e.vehicle_id, v.device_id, v.driver_name, v.plate_number, e.type, e.severity,
			e.latitude, e.longitude, e.started_at, e.last_seen_at, e.occurrences
		FROM events e
		JOIN vehicles v ON v.id = e.vehicle_id
		WHERE e.vehicle_id = $1
			AND e.type = $2
			AND e.severity = $3
			AND e.last_seen_at >= $4
		ORDER BY e.last_seen_at DESC
		LIMIT 1
	`, event.VehicleID, event.Type, event.Severity, event.StartedAt.Add(-window)).Scan(
		&existing.ID, &existing.VehicleID, &existing.DeviceID, &existing.DriverName, &existing.PlateNumber,
		&existing.Type, &existing.Severity, &existing.Latitude, &existing.Longitude,
		&existing.StartedAt, &existing.LastSeenAt, &existing.Occurrences,
	)
	if err != nil && err != pgx.ErrNoRows {
		return models.Event{}, false, err
	}

	if err == nil {
		if err := tx.QueryRow(ctx, `
			UPDATE events
			SET last_seen_at = $2,
				latitude = $3,
				longitude = $4,
				occurrences = occurrences + 1
			WHERE id = $1
			RETURNING id, vehicle_id, type, severity, latitude, longitude, started_at, last_seen_at, occurrences
		`, existing.ID, event.StartedAt, event.Latitude, event.Longitude).Scan(
			&existing.ID, &existing.VehicleID, &existing.Type, &existing.Severity, &existing.Latitude,
			&existing.Longitude, &existing.StartedAt, &existing.LastSeenAt, &existing.Occurrences,
		); err != nil {
			return models.Event{}, false, err
		}

		if _, err := tx.Exec(ctx, `
			UPDATE vehicle_status
			SET last_event_type = $2, last_event_at = $3, updated_at = NOW()
			WHERE vehicle_id = $1
		`, event.VehicleID, event.Type, event.StartedAt); err != nil {
			return models.Event{}, false, err
		}

		existing.DeviceID = event.DeviceID
		existing.DriverName = event.DriverName
		existing.PlateNumber = event.PlateNumber

		if err := tx.Commit(ctx); err != nil {
			return models.Event{}, false, err
		}
		return existing, false, nil
	}

	var created models.Event
	if err := tx.QueryRow(ctx, `
		INSERT INTO events (vehicle_id, type, severity, latitude, longitude, started_at, last_seen_at, occurrences)
		VALUES ($1, $2, $3, $4, $5, $6, $6, 1)
		RETURNING id, vehicle_id, type, severity, latitude, longitude, started_at, last_seen_at, occurrences
	`, event.VehicleID, event.Type, event.Severity, event.Latitude, event.Longitude, event.StartedAt).Scan(
		&created.ID, &created.VehicleID, &created.Type, &created.Severity, &created.Latitude,
		&created.Longitude, &created.StartedAt, &created.LastSeenAt, &created.Occurrences,
	); err != nil {
		return models.Event{}, false, err
	}

	if _, err := tx.Exec(ctx, `
		UPDATE vehicle_status
		SET last_event_type = $2, last_event_at = $3, updated_at = NOW()
		WHERE vehicle_id = $1
	`, event.VehicleID, event.Type, event.StartedAt); err != nil {
		return models.Event{}, false, err
	}

	created.DeviceID = event.DeviceID
	created.DriverName = event.DriverName
	created.PlateNumber = event.PlateNumber

	if err := tx.Commit(ctx); err != nil {
		return models.Event{}, false, err
	}
	return created, true, nil
}

func (r *Repository) ListVehicleStatus(ctx context.Context, offlineAfter time.Duration) ([]models.VehicleStatus, error) {
	result := make([]models.VehicleStatus, 0)
	rows, err := r.pool.Query(ctx, `
		SELECT v.id, v.device_id, v.driver_name, v.plate_number,
			COALESCE(vs.latitude, 0), COALESCE(vs.longitude, 0), COALESCE(vs.speed_kph, 0), COALESCE(vs.course, 0),
			vs.last_gps_at, vs.last_event_type, vs.last_event_at
		FROM vehicles v
		LEFT JOIN vehicle_status vs ON vs.vehicle_id = v.id
		ORDER BY v.id
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	now := time.Now()
	for rows.Next() {
		var item models.VehicleStatus
		var lastGPSAt *time.Time
		var lastEventType *string
		if err := rows.Scan(
			&item.VehicleID, &item.DeviceID, &item.DriverName, &item.PlateNumber,
			&item.Latitude, &item.Longitude, &item.SpeedKPH, &item.Course,
			&lastGPSAt, &lastEventType, &item.LastEventAt,
		); err != nil {
			return nil, err
		}
		if lastGPSAt != nil {
			item.LastGPSAt = *lastGPSAt
			item.Online = now.Sub(*lastGPSAt) <= offlineAfter
		}
		if lastEventType != nil {
			value := models.EventType(*lastEventType)
			item.LastEventType = &value
		}
		result = append(result, item)
	}
	return result, rows.Err()
}

func (r *Repository) GetVehicleDetails(ctx context.Context, vehicleID int64, offlineAfter time.Duration) (models.VehicleStatus, []models.Event, error) {
	statuses, err := r.ListVehicleStatus(ctx, offlineAfter)
	if err != nil {
		return models.VehicleStatus{}, nil, err
	}

	var chosen models.VehicleStatus
	found := false
	for _, item := range statuses {
		if item.VehicleID == vehicleID {
			chosen = item
			found = true
			break
		}
	}
	if !found {
		return models.VehicleStatus{}, nil, pgx.ErrNoRows
	}

	events, err := r.ListEvents(ctx, models.EventFilter{VehicleID: &vehicleID, Limit: 5})
	if err != nil {
		return models.VehicleStatus{}, nil, err
	}
	return chosen, events, nil
}

func (r *Repository) ListEvents(ctx context.Context, filter models.EventFilter) ([]models.Event, error) {
	query, args := buildEventQuery(filter)
	rows, err := r.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	events := make([]models.Event, 0)
	for rows.Next() {
		var item models.Event
		if err := rows.Scan(
			&item.ID, &item.VehicleID, &item.DeviceID, &item.DriverName, &item.PlateNumber,
			&item.Type, &item.Severity, &item.Latitude, &item.Longitude,
			&item.StartedAt, &item.LastSeenAt, &item.Occurrences,
		); err != nil {
			return nil, err
		}
		events = append(events, item)
	}
	return events, rows.Err()
}

func (r *Repository) ExportEventsCSV(ctx context.Context, writer io.Writer, filter models.EventFilter) error {
	filter.Limit = 100000
	filter.Offset = 0
	events, err := r.ListEvents(ctx, filter)
	if err != nil {
		return err
	}

	csvWriter := csv.NewWriter(writer)
	defer csvWriter.Flush()

	header := []string{"id", "vehicle_id", "device_id", "driver_name", "plate_number", "type", "severity", "latitude", "longitude", "started_at", "last_seen_at", "occurrences"}
	if err := csvWriter.Write(header); err != nil {
		return err
	}

	for _, item := range events {
		row := []string{
			fmt.Sprintf("%d", item.ID),
			fmt.Sprintf("%d", item.VehicleID),
			item.DeviceID,
			item.DriverName,
			item.PlateNumber,
			string(item.Type),
			string(item.Severity),
			fmt.Sprintf("%.6f", item.Latitude),
			fmt.Sprintf("%.6f", item.Longitude),
			item.StartedAt.Format(time.RFC3339),
			item.LastSeenAt.Format(time.RFC3339),
			fmt.Sprintf("%d", item.Occurrences),
		}
		if err := csvWriter.Write(row); err != nil {
			return err
		}
	}
	return csvWriter.Error()
}

func (r *Repository) DashboardStats(ctx context.Context, offlineAfter time.Duration) (models.DashboardStats, error) {
	statuses, err := r.ListVehicleStatus(ctx, offlineAfter)
	if err != nil {
		return models.DashboardStats{}, err
	}

	stats := models.DashboardStats{}
	for _, item := range statuses {
		if item.Online {
			stats.OnlineVehicles++
		} else {
			stats.OfflineVehicles++
		}
	}

	if err := r.pool.QueryRow(ctx, `SELECT COUNT(*) FROM events WHERE last_seen_at >= NOW() - INTERVAL '1 hour'`).Scan(&stats.EventsLastHour); err != nil {
		return models.DashboardStats{}, err
	}
	if err := r.pool.QueryRow(ctx, `SELECT COUNT(*) FROM events WHERE last_seen_at >= NOW() - INTERVAL '1 day'`).Scan(&stats.EventsLastDay); err != nil {
		return models.DashboardStats{}, err
	}
	return stats, nil
}

func buildEventQuery(filter models.EventFilter) (string, []any) {
	var sb strings.Builder
	sb.WriteString(`
		SELECT e.id, e.vehicle_id, v.device_id, v.driver_name, v.plate_number,
			e.type, e.severity, e.latitude, e.longitude, e.started_at, e.last_seen_at, e.occurrences
		FROM events e
		JOIN vehicles v ON v.id = e.vehicle_id
		WHERE 1=1
	`)

	args := make([]any, 0, 10)
	index := 1
	appendCond := func(pattern string, values ...any) {
		sb.WriteString(" AND ")
		parts := make([]string, 0, len(values))
		for range values {
			parts = append(parts, fmt.Sprintf("$%d", index))
			index++
		}
		sb.WriteString(fmt.Sprintf(pattern, toAny(parts)...))
		args = append(args, values...)
	}

	if filter.VehicleID != nil {
		appendCond("e.vehicle_id = %s", *filter.VehicleID)
	}
	if filter.Type != nil {
		appendCond("e.type = %s", *filter.Type)
	}
	if filter.Severity != nil {
		appendCond("e.severity = %s", *filter.Severity)
	}
	if filter.From != nil {
		appendCond("e.last_seen_at >= %s", *filter.From)
	}
	if filter.To != nil {
		appendCond("e.last_seen_at <= %s", *filter.To)
	}
	if filter.Search != "" {
		search := "%" + filter.Search + "%"
		appendCond("(v.driver_name ILIKE %s OR v.plate_number ILIKE %s OR v.device_id ILIKE %s)", search, search, search)
	}

	sb.WriteString(" ORDER BY e.last_seen_at DESC")
	limit := filter.Limit
	if limit <= 0 || limit > 500 {
		limit = 100
	}
	sb.WriteString(fmt.Sprintf(" LIMIT $%d OFFSET $%d", index, index+1))
	args = append(args, limit, max(filter.Offset, 0))

	return sb.String(), args
}

func toAny(values []string) []any {
	result := make([]any, len(values))
	for i, value := range values {
		result[i] = value
	}
	return result
}

func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}
