import type { EventFilters, VehicleStatus } from "../types";

interface Props {
  filters: EventFilters;
  vehicles: VehicleStatus[];
  onChange: (filters: EventFilters) => void;
  onExport: () => void;
}

export function FiltersBar({ filters, vehicles, onChange, onExport }: Props) {
  return (
    <section className="panel filters-panel">
      <div className="panel-header">
        <h2>События</h2>
        <button className="button-secondary" onClick={onExport}>
          Экспорт CSV
        </button>
      </div>
      <div className="filters-grid">
        <input
          value={filters.search}
          placeholder="Поиск по водителю, номеру или устройству"
          onChange={(e) => onChange({ ...filters, search: e.target.value })}
        />
        <select
          value={filters.vehicleId}
          onChange={(e) => onChange({ ...filters, vehicleId: e.target.value })}
        >
          <option value="">Все машины</option>
          {vehicles.map((vehicle) => (
            <option key={vehicle.vehicle_id} value={vehicle.vehicle_id}>
              {vehicle.plate_number} - {vehicle.driver_name}
            </option>
          ))}
        </select>
        <select
          value={filters.type}
          onChange={(e) => onChange({ ...filters, type: e.target.value })}
        >
          <option value="">Все типы</option>
          <option value="DROWSINESS">DROWSINESS</option>
          <option value="SPEEDING">SPEEDING</option>
          <option value="HARSH_BRAKING">HARSH_BRAKING</option>
          <option value="COLLISION_WARNING">COLLISION_WARNING</option>
        </select>
        <select
          value={filters.severity}
          onChange={(e) => onChange({ ...filters, severity: e.target.value })}
        >
          <option value="">Все уровни</option>
          <option value="LOW">LOW</option>
          <option value="MEDIUM">MEDIUM</option>
          <option value="CRITICAL">CRITICAL</option>
        </select>
        <input
          type="datetime-local"
          value={filters.from}
          onChange={(e) => onChange({ ...filters, from: e.target.value })}
        />
        <input
          type="datetime-local"
          value={filters.to}
          onChange={(e) => onChange({ ...filters, to: e.target.value })}
        />
      </div>
    </section>
  );
}
