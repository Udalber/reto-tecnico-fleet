package main

import (
	"context"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"github.com/anudr/reto_tecnico/apps/workers/internal/cassandra"
	"github.com/anudr/reto_tecnico/apps/workers/internal/config"
	"github.com/anudr/reto_tecnico/apps/workers/internal/kafka"
	"github.com/anudr/reto_tecnico/apps/workers/internal/worker"
)

func main() {
	log := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo}))

	cfg, err := config.LoadWorkerA()
	if err != nil {
		log.Error("config", "err", err)
		os.Exit(1)
	}

	store, err := cassandra.Connect(cfg.CassandraHosts, cfg.CassandraPort, cfg.CassandraKeyspace)
	if err != nil {
		log.Error("cassandra", "err", err)
		os.Exit(1)
	}
	defer store.Close()

	cons := kafka.NewConsumer(cfg.KafkaBrokers, cfg.TopicHot, cfg.GroupID)
	defer func() {
		if err := cons.Close(); err != nil {
			log.Error("consumer close", "err", err)
		}
	}()

	ctx, cancel := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer cancel()

	proc := &worker.HotProcessor{Cfg: cfg, Store: store, Log: log}
	if err := proc.Run(ctx, cons); err != nil {
		log.Error("worker-cassandra stopped", "err", err)
		os.Exit(1)
	}
	log.Info("worker-cassandra stopped")
}
