package main

import (
	"context"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"github.com/anudr/reto_tecnico/apps/workers/internal/config"
	"github.com/anudr/reto_tecnico/apps/workers/internal/kafka"
	"github.com/anudr/reto_tecnico/apps/workers/internal/postgres"
	"github.com/anudr/reto_tecnico/apps/workers/internal/worker"
)

func main() {
	log := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo}))

	cfg, err := config.LoadWorkerB()
	if err != nil {
		log.Error("config", "err", err)
		os.Exit(1)
	}

	store, err := postgres.Connect(cfg.PostgresDSN())
	if err != nil {
		log.Error("postgres", "err", err)
		os.Exit(1)
	}
	defer func() {
		if err := store.Close(); err != nil {
			log.Error("postgres close", "err", err)
		}
	}()

	cons := kafka.NewConsumer(cfg.KafkaBrokers, cfg.TopicAnalytics, cfg.GroupID)
	defer func() {
		if err := cons.Close(); err != nil {
			log.Error("consumer close", "err", err)
		}
	}()

	ctx, cancel := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer cancel()

	proc := &worker.AnalyticsProcessor{Cfg: cfg, Store: store, Log: log}
	if err := proc.Run(ctx, cons); err != nil {
		log.Error("worker-analytics stopped", "err", err)
		os.Exit(1)
	}
	log.Info("worker-analytics stopped")
}
