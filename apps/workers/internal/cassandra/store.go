package cassandra

import (
	"context"
	"fmt"
	"time"

	"github.com/gocql/gocql"
)

// LatestRow is the current HOT state for a bus (dedup + motion).
type LatestRow struct {
	LastIdemKey  string
	StoppedSince *time.Time
}

// UpsertInput is the full latest-position write.
type UpsertInput struct {
	BusID        string
	Lat          float64
	Lon          float64
	SpeedKmh     *float64
	HeadingDeg   *float64
	TS           time.Time
	UpdatedAt    time.Time
	MotionStatus string
	StoppedSince *time.Time
	RouteID      *string
	Source       string
	LastIdemKey  string
}

// HistoryInput is an optional short-series insert (TTL via table default).
type HistoryInput struct {
	BusID    string
	TS       time.Time
	Lat      float64
	Lon      float64
	SpeedKmh *float64
	IdemKey  string
}

// Store writes HOT tables in Cassandra.
type Store struct {
	session *gocql.Session
}

func Connect(hosts []string, port int, keyspace string) (*Store, error) {
	cluster := gocql.NewCluster(hosts...)
	cluster.Port = port
	cluster.Keyspace = keyspace
	cluster.Consistency = gocql.LocalOne
	cluster.Timeout = 5 * time.Second
	cluster.ConnectTimeout = 10 * time.Second
	cluster.NumConns = 2

	session, err := cluster.CreateSession()
	if err != nil {
		return nil, fmt.Errorf("cassandra connect: %w", err)
	}
	return &Store{session: session}, nil
}

func (s *Store) Close() {
	if s.session != nil {
		s.session.Close()
	}
}

// GetLatest returns last_idem_key and stopped_since for dedup/motion.
// ok=false when the bus has no row yet.
func (s *Store) GetLatest(ctx context.Context, busID string) (LatestRow, bool, error) {
	var lastIdem string
	var stopped *time.Time
	err := s.session.Query(
		`SELECT last_idem_key, stopped_since FROM bus_latest_position WHERE bus_id = ?`,
		busID,
	).WithContext(ctx).Scan(&lastIdem, &stopped)
	if err == gocql.ErrNotFound {
		return LatestRow{}, false, nil
	}
	if err != nil {
		return LatestRow{}, false, fmt.Errorf("cassandra select latest: %w", err)
	}
	return LatestRow{LastIdemKey: lastIdem, StoppedSince: stopped}, true, nil
}

func (s *Store) UpsertLatest(ctx context.Context, in UpsertInput) error {
	err := s.session.Query(
		`INSERT INTO bus_latest_position (
			bus_id, lat, lon, speed_kmh, heading_deg, ts, updated_at,
			motion_status, stopped_since, route_id, source, last_idem_key
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		in.BusID,
		in.Lat,
		in.Lon,
		in.SpeedKmh,
		in.HeadingDeg,
		in.TS,
		in.UpdatedAt,
		in.MotionStatus,
		in.StoppedSince,
		in.RouteID,
		in.Source,
		in.LastIdemKey,
	).WithContext(ctx).Exec()
	if err != nil {
		return fmt.Errorf("cassandra upsert latest: %w", err)
	}
	return nil
}

func (s *Store) InsertHistory(ctx context.Context, in HistoryInput) error {
	err := s.session.Query(
		`INSERT INTO bus_position_history (bus_id, ts, lat, lon, speed_kmh, idem_key)
		 VALUES (?, ?, ?, ?, ?, ?)`,
		in.BusID,
		in.TS,
		in.Lat,
		in.Lon,
		in.SpeedKmh,
		in.IdemKey,
	).WithContext(ctx).Exec()
	if err != nil {
		return fmt.Errorf("cassandra insert history: %w", err)
	}
	return nil
}
