package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/anudr/reto_tecnico/apps/go-ingest/internal/config"
	"github.com/anudr/reto_tecnico/apps/go-ingest/internal/httpapi"
	"github.com/anudr/reto_tecnico/apps/go-ingest/internal/kafka"
)

func main() {
	log := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo}))

	cfg, err := config.Load()
	if err != nil {
		log.Error("config", "err", err)
		os.Exit(1)
	}

	prod := kafka.NewFanOutProducer(cfg.KafkaBrokers, cfg.TopicHot, cfg.TopicAnalytics, cfg.ProduceTimeout, log)
	defer func() {
		if err := prod.Close(); err != nil {
			log.Error("producer close", "err", err)
		}
	}()

	srv := httpapi.NewServer(cfg, prod, log)

	go func() {
		log.Info("go-ingest listening",
			"addr", cfg.Addr,
			"topic_hot", cfg.TopicHot,
			"topic_analytics", cfg.TopicAnalytics,
		)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Error("server stopped", "err", err)
			os.Exit(1)
		}
	}()

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)
	<-stop

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := srv.Shutdown(ctx); err != nil {
		log.Error("shutdown", "err", err)
		os.Exit(1)
	}
	log.Info("go-ingest stopped")
}
