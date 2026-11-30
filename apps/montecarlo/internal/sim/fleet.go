package sim

import (
	cryptorand "crypto/rand"
	"encoding/hex"
	"fmt"
	"math"
	"math/rand/v2"
	"time"
)

// Event is telemetry.event.v1 shape for publishers (no infra imports).
type Event struct {
	BusID      string  `json:"bus_id"`
	TS         string  `json:"ts"`
	Lat        float64 `json:"lat"`
	Lon        float64 `json:"lon"`
	IdemKey    string  `json:"idem_key"`
	SpeedKmh   float64 `json:"speed_kmh"`
	HeadingDeg float64 `json:"heading_deg"`
	Source     string  `json:"source"`
	RouteID    string  `json:"route_id"`
}

// Config drives stochastic fleet motion (SPEC-20-03 defaults).
type Config struct {
	Buses           int
	CenterLat       float64
	CenterLon       float64
	RadiusKm        float64
	StopProbability float64
	MaxSpeedKmh     float64
	RouteCount      int
	BusIDPrefix     string
}

// Bus holds mutable per-vehicle state.
type Bus struct {
	ID      string
	RouteID string
	Lat     float64
	Lon     float64
	Heading float64
	Stopped bool
}

// Fleet owns buses and advances them each tick.
type Fleet struct {
	cfg  Config
	rng  *rand.Rand
	buses []*Bus
}

func NewFleet(cfg Config) *Fleet {
	if cfg.Buses < 1 {
		cfg.Buses = 20
	}
	if cfg.RadiusKm <= 0 {
		cfg.RadiusKm = 10
	}
	if cfg.StopProbability <= 0 {
		cfg.StopProbability = 0.1
	}
	if cfg.MaxSpeedKmh <= 0 {
		cfg.MaxSpeedKmh = 50
	}
	if cfg.RouteCount < 1 {
		cfg.RouteCount = 8
	}
	if cfg.BusIDPrefix == "" {
		cfg.BusIDPrefix = "MC"
	}
	if cfg.CenterLat == 0 && cfg.CenterLon == 0 {
		cfg.CenterLat = 4.7110 // Bogotá
		cfg.CenterLon = -74.0721
	}

	seed := uint64(time.Now().UnixNano())
	f := &Fleet{
		cfg:   cfg,
		rng:   rand.New(rand.NewPCG(seed, seed^0x9e3779b97f4a7c15)),
		buses: make([]*Bus, 0, cfg.Buses),
	}
	for i := 0; i < cfg.Buses; i++ {
		lat, lon := f.randomInRadius()
		f.buses = append(f.buses, &Bus{
			ID:      fmt.Sprintf("%s-%03d", cfg.BusIDPrefix, i+1),
			RouteID: fmt.Sprintf("R%d", (i%cfg.RouteCount)+1),
			Lat:     lat,
			Lon:     lon,
			Heading: f.rng.Float64() * 360,
			Stopped: f.rng.Float64() < cfg.StopProbability,
		})
	}
	return f
}

func (f *Fleet) Buses() []*Bus { return f.buses }

// Tick advances positions and returns one event per bus.
func (f *Fleet) Tick(now time.Time, interval time.Duration) []Event {
	out := make([]Event, 0, len(f.buses))
	hours := interval.Hours()
	if hours <= 0 {
		hours = 3.0 / 3600.0
	}
	for _, b := range f.buses {
		// Re-roll stop each tick.
		b.Stopped = f.rng.Float64() < f.cfg.StopProbability

		speed := 0.0
		if !b.Stopped {
			speed = f.rng.Float64() * f.cfg.MaxSpeedKmh
			// Heading noise (degrees).
			b.Heading = math.Mod(b.Heading+f.rng.NormFloat64()*15+360, 360)
			distKm := speed * hours
			b.Lat, b.Lon = move(b.Lat, b.Lon, b.Heading, distKm)
			// Soft clamp back toward center if outside ~1.2× radius.
			if haversineKm(f.cfg.CenterLat, f.cfg.CenterLon, b.Lat, b.Lon) > f.cfg.RadiusKm*1.2 {
				b.Heading = bearing(b.Lat, b.Lon, f.cfg.CenterLat, f.cfg.CenterLon)
			}
		}

		ts := now.UTC().Format(time.RFC3339Nano)
		out = append(out, Event{
			BusID:      b.ID,
			TS:         ts,
			Lat:        round6(b.Lat),
			Lon:        round6(b.Lon),
			IdemKey:    idemKey(b.ID, ts),
			SpeedKmh:   round1(speed),
			HeadingDeg: round1(b.Heading),
			Source:     "montecarlo",
			RouteID:    b.RouteID,
		})
	}
	return out
}

func (f *Fleet) randomInRadius() (lat, lon float64) {
	// Uniform in disk: r = R * sqrt(u)
	u := f.rng.Float64()
	rKm := f.cfg.RadiusKm * math.Sqrt(u)
	bearingDeg := f.rng.Float64() * 360
	return move(f.cfg.CenterLat, f.cfg.CenterLon, bearingDeg, rKm)
}

func idemKey(busID, ts string) string {
	var nonce [4]byte
	_, _ = cryptorand.Read(nonce[:])
	key := fmt.Sprintf("%s:%s:%s", busID, ts, hex.EncodeToString(nonce[:]))
	if len(key) > 128 {
		key = key[:128]
	}
	return key
}

func round6(v float64) float64 { return math.Round(v*1e6) / 1e6 }
func round1(v float64) float64 { return math.Round(v*10) / 10 }

func move(lat, lon, headingDeg, distKm float64) (float64, float64) {
	const earthKm = 6371.0
	br := headingDeg * math.Pi / 180
	lat1 := lat * math.Pi / 180
	lon1 := lon * math.Pi / 180
	ang := distKm / earthKm

	lat2 := math.Asin(math.Sin(lat1)*math.Cos(ang) + math.Cos(lat1)*math.Sin(ang)*math.Cos(br))
	lon2 := lon1 + math.Atan2(math.Sin(br)*math.Sin(ang)*math.Cos(lat1),
		math.Cos(ang)-math.Sin(lat1)*math.Sin(lat2))

	return lat2 * 180 / math.Pi, lon2 * 180 / math.Pi
}

func haversineKm(lat1, lon1, lat2, lon2 float64) float64 {
	const earthKm = 6371.0
	p1 := lat1 * math.Pi / 180
	p2 := lat2 * math.Pi / 180
	dLat := (lat2 - lat1) * math.Pi / 180
	dLon := (lon2 - lon1) * math.Pi / 180
	a := math.Sin(dLat/2)*math.Sin(dLat/2) +
		math.Cos(p1)*math.Cos(p2)*math.Sin(dLon/2)*math.Sin(dLon/2)
	return 2 * earthKm * math.Atan2(math.Sqrt(a), math.Sqrt(1-a))
}

func bearing(lat1, lon1, lat2, lon2 float64) float64 {
	p1 := lat1 * math.Pi / 180
	p2 := lat2 * math.Pi / 180
	dLon := (lon2 - lon1) * math.Pi / 180
	y := math.Sin(dLon) * math.Cos(p2)
	x := math.Cos(p1)*math.Sin(p2) - math.Sin(p1)*math.Cos(p2)*math.Cos(dLon)
	deg := math.Atan2(y, x) * 180 / math.Pi
	return math.Mod(deg+360, 360)
}
