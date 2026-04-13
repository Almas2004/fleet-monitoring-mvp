import type {
  EventFilters,
  EventItem,
  SnapshotResponse,
  VehicleDetailsResponse,
} from "../types";

const host = window.location.hostname || "localhost";
const protocol = window.location.protocol === "https:" ? "https" : "http";
const wsProtocol = window.location.protocol === "https:" ? "wss" : "ws";

export const API_BASE_URL = `${protocol}://${host}:8080`;
export const WS_URL = `${wsProtocol}://${host}:8080/ws`;

function buildEventQuery(filters: Partial<EventFilters>) {
  const query = new URLSearchParams();
  if (filters.vehicleId) query.set("vehicle_id", filters.vehicleId);
  if (filters.type) query.set("type", filters.type);
  if (filters.severity) query.set("severity", filters.severity);
  if (filters.search) query.set("search", filters.search);
  if (filters.from) query.set("from", new Date(filters.from).toISOString());
  if (filters.to) query.set("to", new Date(filters.to).toISOString());
  query.set("limit", "100");
  return query.toString();
}

async function fetchJSON<T>(path: string): Promise<T> {
  const response = await fetch(`${API_BASE_URL}${path}`);
  if (!response.ok) {
    throw new Error(`Request failed: ${response.status}`);
  }
  return response.json();
}

export function getSnapshot() {
  return fetchJSON<SnapshotResponse>("/api/snapshot");
}

export async function getEvents(filters: EventFilters) {
  const data = await fetchJSON<{ items: EventItem[] }>(
    `/api/events?${buildEventQuery(filters)}`
  );
  return Array.isArray(data.items) ? data.items : [];
}

export function getVehicleDetails(vehicleId: number) {
  return fetchJSON<VehicleDetailsResponse>(`/api/vehicles/${vehicleId}`).then((data) => ({
    ...data,
    events: Array.isArray(data.events) ? data.events : [],
  }));
}

export function buildExportUrl(filters: EventFilters) {
  return `${API_BASE_URL}/api/events/export.csv?${buildEventQuery(filters)}`;
}
