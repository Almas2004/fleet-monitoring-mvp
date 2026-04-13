import type { EventItem, VehicleStatus } from "../types";

interface Props {
  vehicle: VehicleStatus | null;
  events: EventItem[];
}

export function VehicleDetails({ vehicle, events }: Props) {
  return (
    <section className="panel details-panel">
      <div className="panel-header">
        <h2>Машина</h2>
      </div>
      {!vehicle && <div className="empty-state">Выберите машину на карте или в журнале.</div>}
      {vehicle && (
        <>
          <div className="details-grid">
            <div>
              <span className="detail-label">Водитель</span>
              <strong>{vehicle.driver_name}</strong>
            </div>
            <div>
              <span className="detail-label">Номер</span>
              <strong>{vehicle.plate_number}</strong>
            </div>
            <div>
              <span className="detail-label">Устройство</span>
              <strong>{vehicle.device_id}</strong>
            </div>
            <div>
              <span className="detail-label">Скорость</span>
              <strong>{Math.round(vehicle.speed_kph)} km/h</strong>
            </div>
            <div>
              <span className="detail-label">Курс</span>
              <strong>{Math.round(vehicle.course)}°</strong>
            </div>
            <div>
              <span className="detail-label">Статус</span>
              <strong className={vehicle.online ? "ok" : "warn"}>
                {vehicle.online ? "Онлайн" : "Офлайн"}
              </strong>
            </div>
          </div>
          <div className="subsection">
            <h3>Последние события</h3>
            <div className="mini-event-list">
              {events.map((event) => (
                <div key={`${event.id}-${event.last_seen_at}`} className="mini-event-item">
                  <strong>{event.type}</strong>
                  <span>{event.severity}</span>
                  <span>{new Date(event.last_seen_at).toLocaleString()}</span>
                  <span>x{event.occurrences}</span>
                </div>
              ))}
              {events.length === 0 && <div className="empty-state">Событий пока нет.</div>}
            </div>
          </div>
        </>
      )}
    </section>
  );
}
