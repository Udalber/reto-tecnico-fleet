export function formatSpeed(kmh: number | null | undefined): string {
  if (kmh === null || kmh === undefined || Number.isNaN(kmh)) return "—";
  return `${kmh.toFixed(1)} km/h`;
}

export function formatTime(iso: string | null | undefined): string {
  if (!iso) return "—";
  const d = new Date(iso);
  if (Number.isNaN(d.getTime())) return iso;
  return d.toLocaleString();
}

export function motionLabel(status: string): string {
  switch (status) {
    case "moving":
      return "en movimiento";
    case "stopped":
      return "detenido";
    default:
      return "desconocido";
  }
}
