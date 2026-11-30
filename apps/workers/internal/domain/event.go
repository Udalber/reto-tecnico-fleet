package domain

import (
	"encoding/json"
	"fmt"
	"strings"
	"time"
)

// TelemetryEvent is the write-path contract telemetry.event.v1 (no infra imports).
// Lat/Lon are pointers so omitted JSON keys fail validation; explicit 0 is valid.
type TelemetryEvent struct {
	BusID      string   `json:"bus_id"`
	TS         TSValue  `json:"ts"`
	Lat        *float64 `json:"lat"`
	Lon        *float64 `json:"lon"`
	IdemKey    string   `json:"idem_key"`
	SpeedKmh   *float64 `json:"speed_kmh,omitempty"`
	HeadingDeg *float64 `json:"heading_deg,omitempty"`
	Source     string   `json:"source"`
	RouteID    *string  `json:"route_id,omitempty"`
}

// TSValue accepts ISO-8601 date-time string or epoch milliseconds (integer).
type TSValue struct {
	raw json.RawMessage
}

func (t *TSValue) UnmarshalJSON(b []byte) error {
	t.raw = append(t.raw[:0], b...)
	return nil
}

func (t TSValue) MarshalJSON() ([]byte, error) {
	if len(t.raw) == 0 {
		return []byte("null"), nil
	}
	return t.raw, nil
}

func (t TSValue) String() string {
	return string(t.raw)
}

// Time parses the event timestamp (ISO-8601 or epoch ms).
func (t TSValue) Time() (time.Time, error) {
	if len(t.raw) == 0 || string(t.raw) == "null" {
		return time.Time{}, fmt.Errorf("ts is required")
	}
	var asString string
	if err := json.Unmarshal(t.raw, &asString); err == nil {
		if ts, err := time.Parse(time.RFC3339Nano, asString); err == nil {
			return ts.UTC(), nil
		}
		if ts, err := time.Parse(time.RFC3339, asString); err == nil {
			return ts.UTC(), nil
		}
		return time.Time{}, fmt.Errorf("ts must be ISO-8601 date-time")
	}
	var asInt int64
	if err := json.Unmarshal(t.raw, &asInt); err == nil {
		if asInt < 0 {
			return time.Time{}, fmt.Errorf("ts epoch must be >= 0")
		}
		return time.UnixMilli(asInt).UTC(), nil
	}
	return time.Time{}, fmt.Errorf("ts must be ISO-8601 string or epoch ms integer")
}

var allowedSources = map[string]struct{}{
	"mobile":     {},
	"montecarlo": {},
	"k6":         {},
}

// Validate checks required fields and ranges from telemetry.event.v1.
func (e *TelemetryEvent) Validate() error {
	if strings.TrimSpace(e.BusID) == "" {
		return fmt.Errorf("bus_id is required")
	}
	if len(e.BusID) > 64 {
		return fmt.Errorf("bus_id max length is 64")
	}
	if err := e.TS.validate(); err != nil {
		return err
	}
	if e.Lat == nil {
		return fmt.Errorf("lat is required")
	}
	if *e.Lat < -90 || *e.Lat > 90 {
		return fmt.Errorf("lat out of range [-90, 90]")
	}
	if e.Lon == nil {
		return fmt.Errorf("lon is required")
	}
	if *e.Lon < -180 || *e.Lon > 180 {
		return fmt.Errorf("lon out of range [-180, 180]")
	}
	if len(e.IdemKey) < 8 || len(e.IdemKey) > 128 {
		return fmt.Errorf("idem_key length must be 8..128")
	}
	if _, ok := allowedSources[e.Source]; !ok {
		return fmt.Errorf("source must be one of mobile|montecarlo|k6")
	}
	if e.SpeedKmh != nil && (*e.SpeedKmh < 0 || *e.SpeedKmh > 200) {
		return fmt.Errorf("speed_kmh out of range [0, 200]")
	}
	if e.HeadingDeg != nil && (*e.HeadingDeg < 0 || *e.HeadingDeg > 360) {
		return fmt.Errorf("heading_deg out of range [0, 360]")
	}
	if e.RouteID != nil && len(*e.RouteID) > 64 {
		return fmt.Errorf("route_id max length is 64")
	}
	return nil
}

func (t TSValue) validate() error {
	_, err := t.Time()
	return err
}
