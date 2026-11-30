package main

import (
	"context"
	"flag"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"sync"
	"sync/atomic"
	"syscall"
	"time"

	"github.com/anudr/reto_tecnico/apps/montecarlo/internal/publish"
	"github.com/anudr/reto_tecnico/apps/montecarlo/internal/sim"
)

func main() {
	var (
		mode            = flag.String("mode", envOr("MC_MODE", "go"), "go (HTTP→ingest) | kafka (lab)")
		buses           = flag.Int("buses", envInt("MC_BUSES", 20), "number of synthetic buses")
		intervalMs      = flag.Int("interval-ms", envInt("MC_INTERVAL_MS", 3000), "tick interval ms (~ping móvil)")
		durationSec     = flag.Int("duration-sec", envInt("MC_DURATION_SEC", 0), "stop after N seconds (0 = until Ctrl+C)")
		centerLat       = flag.Float64("center-lat", envFloat("MC_CENTER_LAT", 4.7110), "center latitude")
		centerLon       = flag.Float64("center-lon", envFloat("MC_CENTER_LON", -74.0721), "center longitude")
		radiusKm        = flag.Float64("radius-km", envFloat("MC_RADIUS_KM", 10), "motion radius km")
		stopProb        = flag.Float64("stop-probability", envFloat("MC_STOP_PROB", 0.1), "P(stop) per tick")
		maxSpeed        = flag.Float64("max-speed-kmh", envFloat("MC_MAX_SPEED", 50), "max speed km/h")
		ingestURL       = flag.String("ingest-url", envOr("GO_INGEST_BASE_URL", "http://localhost:8080"), "Go ingest base URL (mode=go)")
		token           = flag.String("token", envOr("INGEST_TOKEN", ""), "INGEST_TOKEN for mode=go")
		kafkaBrokers    = flag.String("kafka-brokers", envOr("KAFKA_BROKERS", "localhost:9092"), "brokers (mode=kafka)")
		topicHot        = flag.String("topic-hot", envOr("KAFKA_TOPIC_HOT", "fleet.telemetry.hot.v1"), "HOT topic")
		topicAnalytics  = flag.String("topic-analytics", envOr("KAFKA_TOPIC_ANALYTICS", "fleet.telemetry.analytics.v1"), "ANALYTICS topic")
		concurrency     = flag.Int("concurrency", envInt("MC_CONCURRENCY", 8), "parallel publishes per tick")
		busPrefix       = flag.String("bus-prefix", envOr("MC_BUS_PREFIX", "MC"), "bus_id prefix")
	)
	flag.Parse()

	log := slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo}))

	if *mode == "go" && *token == "" {
		log.Error("INGEST_TOKEN / --token required for mode=go")
		os.Exit(2)
	}

	fleet := sim.NewFleet(sim.Config{
		Buses:           *buses,
		CenterLat:       *centerLat,
		CenterLon:       *centerLon,
		RadiusKm:        *radiusKm,
		StopProbability: *stopProb,
		MaxSpeedKmh:     *maxSpeed,
		BusIDPrefix:     *busPrefix,
	})

	var pub publisher
	var closer interface{ Close() error }

	switch *mode {
	case "go":
		pub = publish.NewHTTPPublisher(*ingestURL, *token)
	case "kafka":
		kp := publish.NewKafkaPublisher(publish.SplitBrokers(*kafkaBrokers), *topicHot, *topicAnalytics)
		pub = kp
		closer = kp
	default:
		log.Error("unknown mode", "mode", *mode)
		os.Exit(2)
	}
	if closer != nil {
		defer closer.Close()
	}

	interval := time.Duration(*intervalMs) * time.Millisecond
	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()

	if *durationSec > 0 {
		var dcancel context.CancelFunc
		ctx, dcancel = context.WithTimeout(ctx, time.Duration(*durationSec)*time.Second)
		defer dcancel()
	}

	log.Info("montecarlo start",
		"mode", *mode,
		"buses", *buses,
		"interval_ms", *intervalMs,
		"duration_sec", *durationSec,
		"center", fmt.Sprintf("%.4f,%.4f", *centerLat, *centerLon),
	)

	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	var sent, failed atomic.Int64
	workers := *concurrency
	if workers < 1 {
		workers = 1
	}

	runTick := func(now time.Time) {
		events := fleet.Tick(now, interval)
		sem := make(chan struct{}, workers)
		var wg sync.WaitGroup
		for _, ev := range events {
			if ctx.Err() != nil {
				break
			}
			wg.Add(1)
			sem <- struct{}{}
			go func(e sim.Event) {
				defer func() {
					<-sem
					wg.Done()
				}()
				if err := pub.Publish(ctx, e); err != nil {
					failed.Add(1)
					log.Warn("publish failed", "bus_id", e.BusID, "err", err)
					return
				}
				sent.Add(1)
			}(ev)
		}
		wg.Wait()
	}

	// First tick immediately.
	runTick(time.Now())

	for {
		select {
		case <-ctx.Done():
			log.Info("montecarlo stop", "sent", sent.Load(), "failed", failed.Load())
			return
		case t := <-ticker.C:
			runTick(t)
		}
	}
}

type publisher interface {
	Publish(ctx context.Context, ev sim.Event) error
}

func envOr(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

func envInt(key string, def int) int {
	v := os.Getenv(key)
	if v == "" {
		return def
	}
	var n int
	if _, err := fmt.Sscanf(v, "%d", &n); err != nil {
		return def
	}
	return n
}

func envFloat(key string, def float64) float64 {
	v := os.Getenv(key)
	if v == "" {
		return def
	}
	var n float64
	if _, err := fmt.Sscanf(v, "%f", &n); err != nil {
		return def
	}
	return n
}
