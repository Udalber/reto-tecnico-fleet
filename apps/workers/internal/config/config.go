package config

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

// WorkerAConfig is Worker A (HOT → Cassandra).
type WorkerAConfig struct {
	KafkaBrokers         []string
	TopicHot             string
	GroupID              string
	CassandraHosts       []string
	CassandraPort        int
	CassandraKeyspace    string
	SpeedStoppedThresh   float64
	HistoryEnabled       bool
	WriteTimeout         time.Duration
	RetryBackoff         time.Duration
	MaxRetryBackoff      time.Duration
}

// WorkerBConfig is Worker B (ANALYTICS → Postgres).
type WorkerBConfig struct {
	KafkaBrokers    []string
	TopicAnalytics  string
	GroupID         string
	PostgresHost    string
	PostgresPort    int
	PostgresDB      string
	PostgresUser    string
	PostgresPassword string
	PostgresSSLMode string
	WriteTimeout    time.Duration
	RetryBackoff    time.Duration
	MaxRetryBackoff time.Duration
}

func LoadWorkerA() (WorkerAConfig, error) {
	cfg := WorkerAConfig{
		TopicHot:           getenv("KAFKA_TOPIC_HOT", "fleet.telemetry.hot.v1"),
		GroupID:            getenv("KAFKA_GROUP_WORKER_A", "fleet-worker-a"),
		CassandraPort:      getenvInt("CASSANDRA_PORT", 9042),
		CassandraKeyspace:  getenv("CASSANDRA_KEYSPACE", "fleet_hot"),
		SpeedStoppedThresh: getenvFloat("SPEED_STOPPED_THRESHOLD", 1.0),
		HistoryEnabled:     getenvBool("WORKER_HISTORY_ENABLED", true),
		WriteTimeout:       getenvDuration("WORKER_WRITE_TIMEOUT", 5*time.Second),
		RetryBackoff:       getenvDuration("WORKER_RETRY_BACKOFF", 500*time.Millisecond),
		MaxRetryBackoff:    getenvDuration("WORKER_MAX_RETRY_BACKOFF", 10*time.Second),
	}
	cfg.KafkaBrokers = splitCSV(getenv("KAFKA_BROKERS", "localhost:9092"))
	cfg.CassandraHosts = splitCSV(getenv("CASSANDRA_CONTACT_POINTS", "127.0.0.1"))

	if len(cfg.KafkaBrokers) == 0 {
		return WorkerAConfig{}, fmt.Errorf("KAFKA_BROKERS is required")
	}
	if cfg.TopicHot == "" {
		return WorkerAConfig{}, fmt.Errorf("KAFKA_TOPIC_HOT is required")
	}
	if cfg.GroupID == "" {
		return WorkerAConfig{}, fmt.Errorf("KAFKA_GROUP_WORKER_A is required")
	}
	if len(cfg.CassandraHosts) == 0 {
		return WorkerAConfig{}, fmt.Errorf("CASSANDRA_CONTACT_POINTS is required")
	}
	if cfg.CassandraKeyspace == "" {
		return WorkerAConfig{}, fmt.Errorf("CASSANDRA_KEYSPACE is required")
	}
	if cfg.SpeedStoppedThresh < 0 {
		return WorkerAConfig{}, fmt.Errorf("SPEED_STOPPED_THRESHOLD must be >= 0")
	}
	return cfg, nil
}

func LoadWorkerB() (WorkerBConfig, error) {
	cfg := WorkerBConfig{
		TopicAnalytics:   getenv("KAFKA_TOPIC_ANALYTICS", "fleet.telemetry.analytics.v1"),
		GroupID:          getenv("KAFKA_GROUP_WORKER_B", "fleet-worker-b"),
		PostgresHost:     getenv("POSTGRES_HOST", "127.0.0.1"),
		PostgresPort:     getenvInt("POSTGRES_PORT", 5432),
		PostgresDB:       getenv("POSTGRES_DB", "fleet_analytics"),
		PostgresUser:     getenv("POSTGRES_USER", "fleet"),
		PostgresPassword: os.Getenv("POSTGRES_PASSWORD"),
		PostgresSSLMode:  getenv("POSTGRES_SSLMODE", "disable"),
		WriteTimeout:     getenvDuration("WORKER_WRITE_TIMEOUT", 5*time.Second),
		RetryBackoff:     getenvDuration("WORKER_RETRY_BACKOFF", 500*time.Millisecond),
		MaxRetryBackoff:  getenvDuration("WORKER_MAX_RETRY_BACKOFF", 10*time.Second),
	}
	cfg.KafkaBrokers = splitCSV(getenv("KAFKA_BROKERS", "localhost:9092"))

	if len(cfg.KafkaBrokers) == 0 {
		return WorkerBConfig{}, fmt.Errorf("KAFKA_BROKERS is required")
	}
	if cfg.TopicAnalytics == "" {
		return WorkerBConfig{}, fmt.Errorf("KAFKA_TOPIC_ANALYTICS is required")
	}
	if cfg.GroupID == "" {
		return WorkerBConfig{}, fmt.Errorf("KAFKA_GROUP_WORKER_B is required")
	}
	if cfg.PostgresHost == "" || cfg.PostgresDB == "" || cfg.PostgresUser == "" {
		return WorkerBConfig{}, fmt.Errorf("POSTGRES_HOST, POSTGRES_DB and POSTGRES_USER are required")
	}
	if cfg.PostgresPassword == "" {
		return WorkerBConfig{}, fmt.Errorf("POSTGRES_PASSWORD is required")
	}
	return cfg, nil
}

// PostgresDSN builds a libpq/pgx connection string (password from env only).
func (c WorkerBConfig) PostgresDSN() string {
	return fmt.Sprintf(
		"postgres://%s:%s@%s:%d/%s?sslmode=%s",
		c.PostgresUser,
		c.PostgresPassword,
		c.PostgresHost,
		c.PostgresPort,
		c.PostgresDB,
		c.PostgresSSLMode,
	)
}

func splitCSV(s string) []string {
	var out []string
	for _, p := range strings.Split(s, ",") {
		p = strings.TrimSpace(p)
		if p != "" {
			out = append(out, p)
		}
	}
	return out
}

func getenv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func getenvInt(key string, fallback int) int {
	v := os.Getenv(key)
	if v == "" {
		return fallback
	}
	n, err := strconv.Atoi(v)
	if err != nil {
		return fallback
	}
	return n
}

func getenvFloat(key string, fallback float64) float64 {
	v := os.Getenv(key)
	if v == "" {
		return fallback
	}
	n, err := strconv.ParseFloat(v, 64)
	if err != nil {
		return fallback
	}
	return n
}

func getenvBool(key string, fallback bool) bool {
	v := os.Getenv(key)
	if v == "" {
		return fallback
	}
	b, err := strconv.ParseBool(v)
	if err != nil {
		return fallback
	}
	return b
}

func getenvDuration(key string, fallback time.Duration) time.Duration {
	v := os.Getenv(key)
	if v == "" {
		return fallback
	}
	d, err := time.ParseDuration(v)
	if err != nil {
		return fallback
	}
	return d
}
