import type { DashboardStats } from "../types";

interface Props {
  stats: DashboardStats;
  connected: boolean;
}

export function StatsCards({ stats, connected }: Props) {
  return (
    <section className="stats-grid">
      <article className="stat-card">
        <span className="stat-label">Соединение</span>
        <strong className={connected ? "ok" : "warn"}>
          {connected ? "Подключено" : "Переподключение"}
        </strong>
      </article>
      <article className="stat-card">
        <span className="stat-label">Машин онлайн</span>
        <strong>{stats.online_vehicles}</strong>
      </article>
      <article className="stat-card">
        <span className="stat-label">Машин офлайн</span>
        <strong>{stats.offline_vehicles}</strong>
      </article>
      <article className="stat-card">
        <span className="stat-label">Событий за час</span>
        <strong>{stats.events_last_hour}</strong>
      </article>
      <article className="stat-card">
        <span className="stat-label">Событий за сутки</span>
        <strong>{stats.events_last_day}</strong>
      </article>
    </section>
  );
}
