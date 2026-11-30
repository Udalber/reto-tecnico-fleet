import { useEffect, useRef } from "react";
import L from "leaflet";
import "leaflet/dist/leaflet.css";
import type { BusPosition } from "../../api/types";
import { formatSpeed, motionLabel } from "../../shared/format";

const DEFAULT_CENTER: L.LatLngExpression = [19.4326, -99.1332];
const DEFAULT_ZOOM = 12;

const MOTION_COLOR: Record<string, string> = {
  moving: "#1a7f4b",
  stopped: "#b45309",
  unknown: "#64748b",
};

function markerIcon(status: string): L.DivIcon {
  const color = MOTION_COLOR[status] ?? MOTION_COLOR.unknown;
  return L.divIcon({
    className: "bus-marker",
    html: `<span style="background:${color}"></span>`,
    iconSize: [16, 16],
    iconAnchor: [8, 8],
  });
}

function popupHtml(bus: BusPosition): string {
  // Texto escapado — Leaflet setea HTML del popup; no usamos React dangerouslySetInnerHTML.
  const esc = (s: string) =>
    s.replace(/&/g, "&amp;").replace(/</g, "&lt;").replace(/>/g, "&gt;");
  return [
    `<strong>${esc(bus.bus_id)}</strong>`,
    motionLabel(bus.motion_status),
    formatSpeed(bus.speed_kmh),
  ].join("<br/>");
}

export interface BusMapProps {
  buses: BusPosition[];
  focusBusId: string | null;
}

export function BusMap({ buses, focusBusId }: BusMapProps) {
  const containerRef = useRef<HTMLDivElement | null>(null);
  const mapRef = useRef<L.Map | null>(null);
  const markersRef = useRef<Map<string, L.Marker>>(new Map());
  const fittedRef = useRef(false);

  useEffect(() => {
    if (!containerRef.current || mapRef.current) return;

    const map = L.map(containerRef.current, {
      zoomControl: true,
      attributionControl: true,
    }).setView(DEFAULT_CENTER, DEFAULT_ZOOM);

    L.tileLayer("https://{s}.tile.openstreetmap.org/{z}/{x}/{y}.png", {
      maxZoom: 19,
      attribution: '&copy; <a href="https://www.openstreetmap.org/copyright">OSM</a>',
    }).addTo(map);

    mapRef.current = map;

    return () => {
      map.remove();
      mapRef.current = null;
      markersRef.current.clear();
      fittedRef.current = false;
    };
  }, []);

  useEffect(() => {
    const map = mapRef.current;
    if (!map) return;

    const seen = new Set<string>();

    for (const bus of buses) {
      seen.add(bus.bus_id);
      const latLng: L.LatLngExpression = [bus.lat, bus.lon];
      let marker = markersRef.current.get(bus.bus_id);
      if (!marker) {
        marker = L.marker(latLng, { icon: markerIcon(bus.motion_status) }).addTo(map);
        markersRef.current.set(bus.bus_id, marker);
      } else {
        marker.setLatLng(latLng);
        marker.setIcon(markerIcon(bus.motion_status));
      }
      marker.bindPopup(popupHtml(bus));
      marker.bindTooltip(bus.bus_id, { direction: "top", offset: [0, -8] });
    }

    for (const [id, marker] of markersRef.current) {
      if (!seen.has(id)) {
        marker.remove();
        markersRef.current.delete(id);
      }
    }

    if (!fittedRef.current && buses.length > 0) {
      const bounds = L.latLngBounds(buses.map((b) => [b.lat, b.lon] as [number, number]));
      if (bounds.isValid()) {
        map.fitBounds(bounds.pad(0.2));
        fittedRef.current = true;
      }
    }
  }, [buses]);

  useEffect(() => {
    if (!focusBusId) return;
    const map = mapRef.current;
    const marker = markersRef.current.get(focusBusId);
    if (!map || !marker) return;
    map.setView(marker.getLatLng(), Math.max(map.getZoom(), 14), { animate: true });
    marker.openPopup();
  }, [focusBusId]);

  return <div ref={containerRef} className="bus-map" role="application" aria-label="Mapa de buses" />;
}
