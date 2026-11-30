import type { BusPosition } from "../../api/types";
import type { PanelStatus } from "./useFleetBuses";
import { formatSpeed, formatTime, motionLabel } from "../../shared/format";

export interface BusPanelProps {
  buses: BusPosition[];
  stopped: BusPosition[];
  status: PanelStatus;
  error: string | null;
  selectedBusId: string | null;
  onSelect: (busId: string) => void;
  onRetry: () => void;
}

export function BusPanel({
  buses,
  stopped,
  status,
  error,
  selectedBusId,
  onSelect,
  onRetry,
}: BusPanelProps) {
  return (
    <aside className="bus-panel">
      <header className="bus-panel__head">
        <h2>Buses</h2>
        <span className="muted">{buses.length}</span>
      </header>

      <div className="alerts" aria-live="polite">
        {status === "ready" && stopped.length === 0 && (
          <p className="alerts__empty">Sin buses detenidos</p>
        )}
        {stopped.length > 0 && (
          <p className="alerts__badge">
            Detenidos ({stopped.length}):{" "}
            {stopped.map((b) => b.bus_id).join(", ")}
          </p>
        )}
      </div>

      {status === "loading" && <p className="panel-state">Cargando…</p>}
      {status === "empty" && <p className="panel-state">Sin datos</p>}
      {status === "error" && (
        <div className="panel-state panel-state--error">
          <p>{error ?? "Error al cargar"}</p>
          <button type="button" onClick={onRetry}>
            Reintentar
          </button>
        </div>
      )}

      {status === "ready" && (
        <div className="bus-table-wrap">
          <table className="bus-table">
            <thead>
              <tr>
                <th>bus_id</th>
                <th>estado</th>
                <th>velocidad</th>
                <th>updated</th>
                <th>ruta</th>
              </tr>
            </thead>
            <tbody>
              {buses.map((b) => (
                <tr
                  key={b.bus_id}
                  className={
                    selectedBusId === b.bus_id
                      ? "is-selected"
                      : b.motion_status === "stopped"
                        ? "is-stopped"
                        : undefined
                  }
                  onClick={() => onSelect(b.bus_id)}
                  onKeyDown={(e) => {
                    if (e.key === "Enter" || e.key === " ") {
                      e.preventDefault();
                      onSelect(b.bus_id);
                    }
                  }}
                  tabIndex={0}
                  role="button"
                >
                  <td>{b.bus_id}</td>
                  <td>{motionLabel(b.motion_status)}</td>
                  <td>{formatSpeed(b.speed_kmh)}</td>
                  <td>{formatTime(b.updated_at)}</td>
                  <td>{b.route_id ?? "—"}</td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      )}
    </aside>
  );
}
