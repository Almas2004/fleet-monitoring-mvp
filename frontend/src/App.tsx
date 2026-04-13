import { useCallback, useEffect, useMemo, useState } from "react";
import { buildExportUrl, getEvents, getSnapshot, getVehicleDetails } from "./api/client";
import { EventJournal } from "./components/EventJournal";
import { FiltersBar } from "./components/FiltersBar";
import { FleetMap } from "./components/FleetMap";
import { StatsCards } from "./components/StatsCards";
import { VehicleDetails } from "./components/VehicleDetails";
import { useRealtime } from "./hooks/useRealtime";
import type { EventFilters, EventItem, SnapshotResponse, VehicleStatus } from "./types";

const initialFilters: EventFilters = {
  vehicleId: "",
  type: "",
  severity: "",
  search: "",
  from: "",
  to: "",
};

export default function App() {
  const [snapshot, setSnapshot] = useState<SnapshotResponse>({
    vehicles: [],
    stats: {
      online_vehicles: 0,
      offline_vehicles: 0,
      events_last_hour: 0,
      events_last_day: 0,
    },
  });
  const [events, setEvents] = useState<EventItem[]>([]);
  const [filters, setFilters] = useState<EventFilters>(initialFilters);
  const [selectedVehicleId, setSelectedVehicleId] = useState<number | null>(null);
  const [selectedVehicle, setSelectedVehicle] = useState<VehicleStatus | null>(null);
  const [selectedVehicleEvents, setSelectedVehicleEvents] = useState<EventItem[]>([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);

  const matchesFilters = useCallback((event: EventItem, currentFilters: EventFilters) => {
    if (currentFilters.vehicleId && Number(currentFilters.vehicleId) !== event.vehicle_id) {
      return false;
    }
    if (currentFilters.type && currentFilters.type !== event.type) {
      return false;
    }
    if (currentFilters.severity && currentFilters.severity !== event.severity) {
      return false;
    }
    if (currentFilters.search) {
      const haystack = `${event.driver_name} ${event.plate_number} ${event.device_id}`.toLowerCase();
      if (!haystack.includes(currentFilters.search.toLowerCase())) {
        return false;
      }
    }
    if (currentFilters.from && new Date(event.last_seen_at) < new Date(currentFilters.from)) {
      return false;
    }
    if (currentFilters.to && new Date(event.last_seen_at) > new Date(currentFilters.to)) {
      return false;
    }
    return true;
  }, []);

  const reloadSnapshot = useCallback(async () => {
    const data = await getSnapshot();
    setSnapshot(data);
  }, []);

  const reloadEvents = useCallback(async () => {
    const items = await getEvents(filters);
    setEvents(items);
  }, [filters]);

  const loadVehicleDetails = useCallback(async (vehicleId: number) => {
    const data = await getVehicleDetails(vehicleId);
    setSelectedVehicle(data.vehicle);
    setSelectedVehicleEvents(data.events);
  }, []);

  useEffect(() => {
    let active = true;
    async function bootstrap() {
      try {
        setLoading(true);
        setError(null);
        const [snapshotData, eventItems] = await Promise.all([getSnapshot(), getEvents(filters)]);
        if (!active) return;
        setSnapshot(snapshotData);
        setEvents(eventItems);
      } catch (err) {
        if (!active) return;
        setError(err instanceof Error ? err.message : "Failed to load data");
      } finally {
        if (active) setLoading(false);
      }
    }
    bootstrap();
    return () => {
      active = false;
    };
  }, []);

  useEffect(() => {
    reloadEvents().catch((err) => {
      setError(err instanceof Error ? err.message : "Failed to load events");
    });
  }, [reloadEvents]);

  useEffect(() => {
    if (!selectedVehicleId) {
      setSelectedVehicle(null);
      setSelectedVehicleEvents([]);
      return;
    }
    loadVehicleDetails(selectedVehicleId).catch((err) => {
      setError(err instanceof Error ? err.message : "Failed to load vehicle details");
    });
  }, [selectedVehicleId, loadVehicleDetails]);

  const handleGPS = useCallback(
    (vehicle: VehicleStatus) => {
      setSnapshot((current) => {
        const vehicles = current.vehicles.some((item) => item.vehicle_id === vehicle.vehicle_id)
          ? current.vehicles.map((item) => (item.vehicle_id === vehicle.vehicle_id ? vehicle : item))
          : [vehicle, ...current.vehicles];
        const onlineCount = vehicles.filter((item) => item.online).length;
        return {
          ...current,
          vehicles,
          stats: {
            ...current.stats,
            online_vehicles: onlineCount,
            offline_vehicles: Math.max(0, vehicles.length - onlineCount),
          },
        };
      });

      if (selectedVehicleId === vehicle.vehicle_id) {
        setSelectedVehicle(vehicle);
      }
    },
    [selectedVehicleId]
  );

  const handleEvent = useCallback(
    (event: EventItem) => {
      setEvents((current) => {
        if (!matchesFilters(event, filters)) {
          return current;
        }
        const next = [event, ...current.filter((item) => item.id !== event.id)];
        return next.slice(0, 100);
      });

      setSnapshot((current) => ({
        ...current,
        stats: {
          ...current.stats,
          events_last_hour: current.stats.events_last_hour + 1,
          events_last_day: current.stats.events_last_day + 1,
        },
      }));

      if (selectedVehicleId === event.vehicle_id) {
        loadVehicleDetails(event.vehicle_id).catch(() => undefined);
      }
    },
    [filters, loadVehicleDetails, matchesFilters, selectedVehicleId]
  );

  const connected = useRealtime({ onGPS: handleGPS, onEvent: handleEvent });

  const visibleVehicles = useMemo(() => snapshot.vehicles, [snapshot.vehicles]);

  const handleExport = () => {
    window.open(buildExportUrl(filters), "_blank");
  };

  const selectVehicle = (vehicleId: number) => {
    setSelectedVehicleId(vehicleId);
  };

  if (loading) {
    return <div className="page-state">Загрузка данных...</div>;
  }

  if (error && snapshot.vehicles.length === 0) {
    return <div className="page-state">Не удалось загрузить данные: {error}</div>;
  }

  return (
    <div className="layout">
      <header className="hero">
        <div>
          <p className="eyebrow">Мониторинг автопарка</p>
          <h1>Панель диспетчера</h1>
          <p className="hero-copy">Текущее состояние машин и журнал событий.</p>
        </div>
        <button className="button-primary" onClick={() => Promise.all([reloadSnapshot(), reloadEvents()])}>
          Обновить
        </button>
      </header>

      {error && <div className="inline-error">{error}</div>}

      <StatsCards stats={snapshot.stats} connected={connected} />

      <div className="content-grid">
        <FleetMap
          vehicles={visibleVehicles}
          selectedVehicleId={selectedVehicleId}
          onSelect={selectVehicle}
        />
        <VehicleDetails vehicle={selectedVehicle} events={selectedVehicleEvents} />
      </div>

      <FiltersBar filters={filters} vehicles={snapshot.vehicles} onChange={setFilters} onExport={handleExport} />

      <EventJournal events={events} selectedVehicleId={selectedVehicleId} onSelectVehicle={selectVehicle} />
    </div>
  );
}
