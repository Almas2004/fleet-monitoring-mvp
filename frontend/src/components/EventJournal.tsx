import type { EventItem } from "../types";

interface Props {
  events: EventItem[];
  selectedVehicleId: number | null;
  onSelectVehicle: (vehicleId: number) => void;
}

function severityClass(severity: EventItem["severity"]) {
  switch (severity) {
    case "CRITICAL":
      return "badge-critical";
    case "MEDIUM":
      return "badge-medium";
    default:
      return "badge-low";
  }
}

export function EventJournal({ events, selectedVehicleId, onSelectVehicle }: Props) {
  return (
    <section className="panel journal-panel">
      <div className="panel-header">
        <h2>Журнал событий</h2>
        <span>{events.length} записей</span>
      </div>
      <div className="event-list">
        {events.map((event) => (
          <button
            key={event.id}
            className={`event-item ${selectedVehicleId === event.vehicle_id ? "event-item-active" : ""}`}
            onClick={() => onSelectVehicle(event.vehicle_id)}
          >
            <div className="event-main">
              <strong>{event.type}</strong>
              <span className={`badge ${severityClass(event.severity)}`}>{event.severity}</span>
            </div>
            <div className="event-meta">
              <span>{event.plate_number}</span>
              <span>{event.driver_name}</span>
              <span>{new Date(event.last_seen_at).toLocaleString()}</span>
            </div>
            <div className="event-meta">
              <span>Повторов: {event.occurrences}</span>
            </div>
          </button>
        ))}
        {events.length === 0 && <div className="empty-state">По выбранным фильтрам событий нет.</div>}
      </div>
    </section>
  );
}
