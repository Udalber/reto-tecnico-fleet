package worker

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"sync/atomic"
	"time"

	"github.com/anudr/reto_tecnico/apps/workers/internal/config"
	"github.com/anudr/reto_tecnico/apps/workers/internal/domain"
	"github.com/anudr/reto_tecnico/apps/workers/internal/kafka"
	"github.com/anudr/reto_tecnico/apps/workers/internal/postgres"
)

// AnalyticsProcessor is Worker B: ANALYTICS topic → Postgres (no Cassandra).
type AnalyticsProcessor struct {
	Cfg     config.WorkerBConfig
	Store   *postgres.Store
	Log     *slog.Logger
	Invalid atomic.Int64
}

func (p *AnalyticsProcessor) Run(ctx context.Context, cons *kafka.Consumer) error {
	p.Log.Info("worker-analytics started",
		"topic", p.Cfg.TopicAnalytics,
		"group", p.Cfg.GroupID,
		"postgres_host", p.Cfg.PostgresHost,
		"postgres_db", p.Cfg.PostgresDB,
	)

	for {
		msg, err := cons.Fetch(ctx)
		if err != nil {
			if errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
				return nil
			}
			return err
		}

		backoff := p.Cfg.RetryBackoff
		for {
			err := p.handle(ctx, msg.Value)
			if err == nil {
				break
			}
			var inv *invalidError
			if errors.As(err, &inv) {
				n := p.Invalid.Add(1)
				p.Log.Warn("invalid message skipped",
					"metric", "worker_b_invalid_skip",
					"count", n,
					"reason", inv.Reason,
					"partition", msg.Partition,
					"offset", msg.Offset,
				)
				break
			}
			p.Log.Error("postgres write failed; will retry without commit",
				"err", err,
				"partition", msg.Partition,
				"offset", msg.Offset,
				"backoff", backoff.String(),
			)
			select {
			case <-ctx.Done():
				return nil
			case <-time.After(backoff):
			}
			if backoff < p.Cfg.MaxRetryBackoff {
				backoff *= 2
				if backoff > p.Cfg.MaxRetryBackoff {
					backoff = p.Cfg.MaxRetryBackoff
				}
			}
		}

		if err := cons.Commit(ctx, msg); err != nil {
			p.Log.Error("commit failed", "err", err)
			return err
		}
	}
}

func (p *AnalyticsProcessor) handle(ctx context.Context, raw []byte) error {
	var ev domain.TelemetryEvent
	if err := json.Unmarshal(raw, &ev); err != nil {
		return &invalidError{Reason: "invalid_json"}
	}
	if err := ev.Validate(); err != nil {
		return &invalidError{Reason: err.Error()}
	}

	ts, err := ev.TS.Time()
	if err != nil {
		return &invalidError{Reason: err.Error()}
	}

	writeCtx, cancel := context.WithTimeout(ctx, p.Cfg.WriteTimeout)
	defer cancel()

	if err := p.Store.InsertFact(writeCtx, postgres.FactInput{
		BusID:      ev.BusID,
		TS:         ts,
		Lat:        *ev.Lat,
		Lon:        *ev.Lon,
		SpeedKmh:   ev.SpeedKmh,
		HeadingDeg: ev.HeadingDeg,
		Source:     ev.Source,
		RouteID:    ev.RouteID,
		IdemKey:    ev.IdemKey,
	}); err != nil {
		return err
	}

	p.Log.Info("analytics fact upserted",
		"bus_id", ev.BusID,
		"idem_key", ev.IdemKey,
	)
	return nil
}
