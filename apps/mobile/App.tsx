import { StatusBar } from "expo-status-bar";
import { useEffect, useRef, useState } from "react";
import {
  Pressable,
  SafeAreaView,
  StyleSheet,
  Text,
  View,
} from "react-native";

import { getConfig } from "./src/config/env";
import { startPingLoop } from "./src/telemetry/loop";
import type { PingStatus, TelemetryEventV1 } from "./src/telemetry/types";

export default function App() {
  const cfg = getConfig();
  const [status, setStatus] = useState<PingStatus>("idle");
  const [detail, setDetail] = useState("");
  const [queueCount, setQueueCount] = useState(0);
  const [lastOk, setLastOk] = useState<{
    event: TelemetryEventV1;
    at: Date;
  } | null>(null);
  const [running, setRunning] = useState(false);
  const [forceOffline, setForceOffline] = useState(false);
  const offlineRef = useRef(forceOffline);
  offlineRef.current = forceOffline;

  useEffect(() => {
    if (!running) {
      setStatus("idle");
      return;
    }
    const stop = startPingLoop({
      onStatus: (s, d) => {
        setStatus(s);
        setDetail(d ?? "");
      },
      onLastOk: (event, at) => setLastOk({ event, at }),
      onQueueCount: setQueueCount,
      forceOffline: () => offlineRef.current,
    });
    return stop;
  }, [running]);

  return (
    <SafeAreaView style={styles.root}>
      <StatusBar style="dark" />
      <Text style={styles.title}>Fleet Driver</Text>
      <Text style={styles.sub}>Ping → Go ingest · source=mobile</Text>

      <View style={styles.block}>
        <Text style={styles.label}>bus_id</Text>
        <Text style={styles.value}>{cfg.busId}</Text>
        <Text style={styles.label}>ingest</Text>
        <Text style={styles.valueMono}>{cfg.goIngestBaseUrl}</Text>
        <Text style={styles.label}>token</Text>
        <Text style={styles.value}>
          {cfg.ingestToken ? "configurado" : "vacío (error al enviar)"}
        </Text>
      </View>

      <View style={styles.block}>
        <Text style={styles.label}>estado</Text>
        <Text style={[styles.status, statusStyle(status)]}>{status}</Text>
        {detail ? <Text style={styles.detail}>{detail}</Text> : null}
        <Text style={styles.label}>cola offline</Text>
        <Text style={styles.value}>{queueCount}</Text>
        {lastOk ? (
          <>
            <Text style={styles.label}>último 202</Text>
            <Text style={styles.valueMono}>
              {lastOk.event.lat.toFixed(5)}, {lastOk.event.lon.toFixed(5)}
            </Text>
            <Text style={styles.detail}>{lastOk.at.toISOString()}</Text>
          </>
        ) : null}
      </View>

      <View style={styles.actions}>
        <Pressable
          style={[styles.btn, running ? styles.btnStop : styles.btnGo]}
          onPress={() => setRunning((v) => !v)}
        >
          <Text style={styles.btnText}>{running ? "Detener" : "Iniciar ping"}</Text>
        </Pressable>
        <Pressable
          style={[styles.btn, forceOffline ? styles.btnWarn : styles.btnSecondary]}
          onPress={() => setForceOffline((v) => !v)}
        >
          <Text style={styles.btnText}>
            {forceOffline ? "Offline ON" : "Simular offline"}
          </Text>
        </Pressable>
      </View>

      <Text style={styles.hint}>
        MVP: coords mock (Bogotá). GPS real y SQLite = follow-up. Foreground-only.
      </Text>
    </SafeAreaView>
  );
}

function statusStyle(s: PingStatus) {
  switch (s) {
    case "ok":
      return { color: "#1a7f4b" };
    case "error":
      return { color: "#b42318" };
    case "sending":
      return { color: "#175cd3" };
    case "queued":
      return { color: "#b54708" };
    default:
      return { color: "#344054" };
  }
}

const styles = StyleSheet.create({
  root: {
    flex: 1,
    backgroundColor: "#f2f4f7",
    paddingHorizontal: 20,
    paddingTop: 24,
    gap: 16,
  },
  title: {
    fontSize: 28,
    fontWeight: "700",
    color: "#101828",
  },
  sub: {
    fontSize: 14,
    color: "#475467",
    marginTop: -8,
  },
  block: {
    backgroundColor: "#fff",
    borderRadius: 12,
    padding: 16,
    gap: 4,
    borderWidth: 1,
    borderColor: "#e4e7ec",
  },
  label: {
    marginTop: 8,
    fontSize: 12,
    color: "#667085",
    textTransform: "uppercase",
    letterSpacing: 0.4,
  },
  value: {
    fontSize: 16,
    color: "#101828",
  },
  valueMono: {
    fontSize: 14,
    color: "#101828",
    fontFamily: "monospace",
  },
  status: {
    fontSize: 22,
    fontWeight: "700",
    textTransform: "uppercase",
  },
  detail: {
    fontSize: 13,
    color: "#667085",
  },
  actions: {
    gap: 10,
  },
  btn: {
    paddingVertical: 14,
    borderRadius: 10,
    alignItems: "center",
  },
  btnGo: { backgroundColor: "#1570ef" },
  btnStop: { backgroundColor: "#667085" },
  btnSecondary: { backgroundColor: "#344054" },
  btnWarn: { backgroundColor: "#b54708" },
  btnText: {
    color: "#fff",
    fontWeight: "600",
    fontSize: 16,
  },
  hint: {
    fontSize: 12,
    color: "#98a2b3",
    marginTop: "auto",
    marginBottom: 16,
  },
});
