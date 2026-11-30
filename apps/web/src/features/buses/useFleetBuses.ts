import { useCallback, useEffect, useMemo, useState } from "react";
import { ApiError, fetchBuses } from "../../api/client";
import { openPositionStream } from "../../api/stream";
import type { BusPosition, StreamStatus } from "../../api/types";

export type PanelStatus = "loading" | "empty" | "error" | "ready";

function indexById(buses: BusPosition[]): Record<string, BusPosition> {
  const map: Record<string, BusPosition> = {};
  for (const b of buses) {
    map[b.bus_id] = b;
  }
  return map;
}

export function useFleetBuses() {
  const [byId, setById] = useState<Record<string, BusPosition>>({});
  const [panelStatus, setPanelStatus] = useState<PanelStatus>("loading");
  const [snapshotError, setSnapshotError] = useState<string | null>(null);
  const [streamStatus, setStreamStatus] = useState<StreamStatus>("idle");
  const [selectedBusId, setSelectedBusId] = useState<string | null>(null);
  const [generatedAt, setGeneratedAt] = useState<string | null>(null);

  const loadSnapshot = useCallback(async () => {
    setPanelStatus("loading");
    setSnapshotError(null);
    try {
      const listing = await fetchBuses();
      setById(indexById(listing.buses));
      setGeneratedAt(listing.generated_at);
      setPanelStatus(listing.buses.length === 0 ? "empty" : "ready");
    } catch (err) {
      const msg =
        err instanceof ApiError ? err.message : "Error al cargar buses";
      setSnapshotError(msg);
      setPanelStatus("error");
    }
  }, []);

  useEffect(() => {
    void loadSnapshot();
  }, [loadSnapshot]);

  useEffect(() => {
    const stop = openPositionStream({
      onStatus: setStreamStatus,
      onSnapshot: (buses, at) => {
        // FastAPI emite snapshot completo (buses.list.v1) — reemplazar flota.
        setById(indexById(buses));
        setGeneratedAt(at);
        setSnapshotError(null);
        setPanelStatus(buses.length === 0 ? "empty" : "ready");
      },
    });
    return stop;
  }, []);

  const buses = useMemo(
    () => Object.values(byId).sort((a, b) => a.bus_id.localeCompare(b.bus_id)),
    [byId],
  );

  const stopped = useMemo(
    () => buses.filter((b) => b.motion_status === "stopped"),
    [buses],
  );

  return {
    buses,
    stopped,
    panelStatus,
    snapshotError,
    streamStatus,
    selectedBusId,
    setSelectedBusId,
    generatedAt,
    reloadSnapshot: loadSnapshot,
  };
}
