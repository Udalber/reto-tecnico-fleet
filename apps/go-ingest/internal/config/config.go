package config

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

// Config holds runtime settings for the ingest gateway (env only; no secrets in code).
type Config struct {
	Addr              string
	IngestToken       string
	KafkaBrokers      []string
	TopicHot          string
	TopicAnalytics    string
	MaxBodyBytes      int64
	RateLimitRPS      float64
	RateLimitBurst    int
	ReadHeaderTimeout time.Duration
	ReadTimeout       time.Duration
	WriteTimeout      time.Duration
	IdleTimeout       time.Duration
	ProduceTimeout    time.Duration
}

func Load() (Config, error) {
	cfg := Config{
		Addr:              getenv("GO_INGEST_ADDR", "0.0.0.0:8080"),
		IngestToken:       os.Getenv("INGEST_TOKEN"),
		TopicHot:          getenv("KAFKA_TOPIC_HOT", "fleet.telemetry.hot.v1"),
		TopicAnalytics:    getenv("KAFKA_TOPIC_ANALYTICS", "fleet.telemetry.analytics.v1"),
		MaxBodyBytes:      int64(getenvInt("MAX_BODY_BYTES", 32*1024)),
		RateLimitRPS:      getenvFloat("RATE_LIMIT_RPS", 100),
		RateLimitBurst:    getenvInt("RATE_LIMIT_BURST", 20),
		ReadHeaderTimeout: getenvDuration("HTTP_READ_HEADER_TIMEOUT", 5*time.Second),
		ReadTimeout:       getenvDuration("HTTP_READ_TIMEOUT", 10*time.Second),
		WriteTimeout:      getenvDuration("HTTP_WRITE_TIMEOUT", 10*time.Second),
		IdleTimeout:       getenvDuration("HTTP_IDLE_TIMEOUT", 60*time.Second),
		ProduceTimeout:    getenvDuration("KAFKA_PRODUCE_TIMEOUT", 5*time.Second),
	}

	brokers := getenv("KAFKA_BROKERS", "localhost:9092")
	for _, b := range strings.Split(brokers, ",") {
		b = strings.TrimSpace(b)
		if b != "" {
			cfg.KafkaBrokers = append(cfg.KafkaBrokers, b)
		}
	}

	if cfg.IngestToken == "" {
		return Config{}, fmt.Errorf("INGEST_TOKEN is required")
	}
	if len(cfg.KafkaBrokers) == 0 {
		return Config{}, fmt.Errorf("KAFKA_BROKERS is required")
	}
	if cfg.TopicHot == "" || cfg.TopicAnalytics == "" {
		return Config{}, fmt.Errorf("KAFKA_TOPIC_HOT and KAFKA_TOPIC_ANALYTICS are required")
	}
	if cfg.MaxBodyBytes < 1024 {
		return Config{}, fmt.Errorf("MAX_BODY_BYTES must be >= 1024")
	}
	return cfg, nil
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
