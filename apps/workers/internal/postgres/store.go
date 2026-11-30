package postgres

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	_ "github.com/jackc/pgx/v5/stdlib"
)

// FactInput maps telemetry.event.v1 → telemetry_facts.
type FactInput struct {
	BusID      string
	TS         time.Time
	Lat        float64
	Lon        float64
	SpeedKmh   *float64
	HeadingDeg *float64
	Source     string
	RouteID    *string
	IdemKey    string
}

// Store inserts analytics facts (no Cassandra).
type Store struct {
	db *sql.DB
}

func Connect(dsn string) (*Store, error) {
	db, err := sql.Open("pgx", dsn)
	if err != nil {
		return nil, fmt.Errorf("postgres open: %w", err)
	}
	db.SetMaxOpenConns(4)
	db.SetMaxIdleConns(2)
	db.SetConnMaxLifetime(30 * time.Minute)

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := db.PingContext(ctx); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("postgres ping: %w", err)
	}
	return &Store{db: db}, nil
}

func (s *Store) Close() error {
	if s.db == nil {
		return nil
	}
	return s.db.Close()
}

// InsertFact inserts a row; ON CONFLICT (idem_key) DO NOTHING is success (idempotent).
func (s *Store) InsertFact(ctx context.Context, in FactInput) error {
	_, err := s.db.ExecContext(ctx, `
		INSERT INTO telemetry_facts (
			bus_id, ts, lat, lon, speed_kmh, heading_deg, source, route_id, idem_key
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
		ON CONFLICT (idem_key) DO NOTHING`,
		in.BusID,
		in.TS,
		in.Lat,
		in.Lon,
		nullableFloat(in.SpeedKmh),
		nullableFloat(in.HeadingDeg),
		in.Source,
		nullableString(in.RouteID),
		in.IdemKey,
	)
	if err != nil {
		return fmt.Errorf("postgres insert fact: %w", err)
	}
	return nil
}

func nullableFloat(v *float64) any {
	if v == nil {
		return nil
	}
	return *v
}

func nullableString(v *string) any {
	if v == nil {
		return nil
	}
	return *v
}
