import Constants from "expo-constants";

export type AppConfig = {
  goIngestBaseUrl: string;
  busId: string;
  ingestToken: string;
  pingIntervalMs: number;
};

type Extra = {
  goIngestBaseUrl?: string;
  busId?: string;
  ingestToken?: string;
  pingIntervalMs?: number;
};

function readExtra(): Extra {
  return (Constants.expoConfig?.extra ?? {}) as Extra;
}

/** Config de build / env. Token vacío → UI error al enviar (no loop ciego). */
export function getConfig(): AppConfig {
  const extra = readExtra();
  const interval = Number(extra.pingIntervalMs ?? 3000);
  return {
    goIngestBaseUrl: (extra.goIngestBaseUrl || "http://10.0.2.2:8080").replace(
      /\/$/,
      "",
    ),
    busId: extra.busId || "BUS-MOBILE-001",
    ingestToken: extra.ingestToken || "",
    pingIntervalMs: Number.isFinite(interval) && interval > 0 ? interval : 3000,
  };
}
