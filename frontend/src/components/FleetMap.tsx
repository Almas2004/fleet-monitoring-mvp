import { CircleMarker, MapContainer, Popup, TileLayer } from "react-leaflet";
import type { VehicleStatus } from "../types";

interface Props {
  vehicles: VehicleStatus[];
  selectedVehicleId: number | null;
  onSelect: (vehicleId: number) => void;
}

const center: [number, number] = [43.238949, 76.889709];

export function FleetMap({ vehicles, selectedVehicleId, onSelect }: Props) {
  return (
    <section className="panel map-panel">
      <div className="panel-header">
        <h2>Карта</h2>
      </div>
      <MapContainer center={center} zoom={11} scrollWheelZoom className="map">
        <TileLayer
          attribution='&copy; <a href="https://www.openstreetmap.org/copyright">OpenStreetMap</a>'
          url="https://{s}.tile.openstreetmap.org/{z}/{x}/{y}.png"
        />
        {vehicles
          .filter((vehicle) => vehicle.last_gps_at)
          .map((vehicle) => (
            <CircleMarker
              key={vehicle.vehicle_id}
              center={[vehicle.latitude, vehicle.longitude]}
              pathOptions={{
                color: vehicle.online ? "#147d64" : "#6b7280",
                fillColor:
                  selectedVehicleId === vehicle.vehicle_id ? "#ea580c" : vehicle.online ? "#10b981" : "#9ca3af",
                fillOpacity: 0.9,
              }}
              radius={selectedVehicleId === vehicle.vehicle_id ? 10 : 7}
              eventHandlers={{ click: () => onSelect(vehicle.vehicle_id) }}
            >
              <Popup>
                <strong>{vehicle.plate_number}</strong>
                <div>{vehicle.driver_name}</div>
                <div>{Math.round(vehicle.speed_kph)} km/h</div>
              </Popup>
            </CircleMarker>
          ))}
      </MapContainer>
    </section>
  );
}
