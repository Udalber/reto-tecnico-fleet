import { BusMap } from "./features/map/BusMap";
import { BusPanel } from "./features/buses/BusPanel";
import { useFleetBuses } from "./features/buses/useFleetBuses";
import { ChatPanel } from "./features/chat/ChatPanel";
import { StreamStatusBadge } from "./shared/StreamStatusBadge";
import { getApiBaseUrl } from "./api/client";
import { formatTime } from "./shared/format";

export default function App() {
  const fleet = useFleetBuses();

  return (
    <div className="app">
      <header className="topbar">
        <div className="topbar__brand">
          <h1>Fleet Portal</h1>
          <p className="muted">Solo FastAPI · {getApiBaseUrl()}</p>
        </div>
        <div className="topbar__meta">
          <StreamStatusBadge status={fleet.streamStatus} />
          {fleet.generatedAt && (
            <span className="muted">snapshot {formatTime(fleet.generatedAt)}</span>
          )}
          {fleet.streamStatus === "error" && (
            <span className="banner-error">Stream caído — reintentando… (último estado en mapa)</span>
          )}
        </div>
      </header>

      <main className="layout">
        <section className="layout__map">
          <BusMap buses={fleet.buses} focusBusId={fleet.selectedBusId} />
        </section>
        <div className="layout__side">
          <BusPanel
            buses={fleet.buses}
            stopped={fleet.stopped}
            status={fleet.panelStatus}
            error={fleet.snapshotError}
            selectedBusId={fleet.selectedBusId}
            onSelect={fleet.setSelectedBusId}
            onRetry={() => void fleet.reloadSnapshot()}
          />
          <ChatPanel />
        </div>
      </main>
    </div>
  );
}
