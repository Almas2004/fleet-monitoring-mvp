export type EventType =
  | "DROWSINESS"
  | "SPEEDING"
  | "HARSH_BRAKING"
  | "COLLISION_WARNING";

export type Severity = "LOW" | "MEDIUM" | "CRITICAL";

export interface VehicleStatus {
  vehicle_id: number;
  device_id: string;
  driver_name: string;
  plate_number: string;
  latitude: number;
  longitude: number;
  speed_kph: number;
  course: number;
  last_gps_at: string;
  last_event_type?: EventType;
  last_event_at?: string;
  online: boolean;
}

export interface EventItem {
  id: number;
  vehicle_id: number;
  device_id: string;
  driver_name: string;
  plate_number: string;
  type: EventType;
  severity: Severity;
  latitude: number;
  longitude: number;
  started_at: string;
  last_seen_at: string;
  occurrences: number;
}

export interface DashboardStats {
  online_vehicles: number;
  offline_vehicles: number;
  events_last_hour: number;
  events_last_day: number;
}

export interface SnapshotResponse {
  vehicles: VehicleStatus[];
  stats: DashboardStats;
}

export interface VehicleDetailsResponse {
  vehicle: VehicleStatus;
  events: EventItem[];
}

export interface EventFilters {
  vehicleId: string;
  type: string;
  severity: string;
  search: string;
  from: string;
  to: string;
}

export interface WsMessage<T = unknown> {
  type: "gps_update" | "event_created" | "event_updated";
  payload: T;
}
