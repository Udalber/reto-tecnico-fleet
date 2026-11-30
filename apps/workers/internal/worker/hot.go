package worker

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"sync/atomic"
	"time"

	"github.com/anudr/reto_tecnico/apps/workers/internal/cassandra"
	"github.com/anudr/reto_tecnico/apps/workers/internal/config"
	"github.com/anudr/reto_tecnico/apps/workers/internal/domain"
	"github.com/anudr/reto_tecnico/apps/workers/internal/kafka"
)

// HotProcessor is Worker A: HOT topic → Cassandra.
type HotProcessor struct {
	Cfg     config.WorkerAConfig
	Store   *cassandra.Store
	Log     *slog.Logger
	Invalid atomic.Int64
}

func (p *HotProcessor) Run(ctx context.Context, cons *kafka.Consumer) error {
	p.Log.Info("worker-cassandra started",
		"topic", p.Cfg.TopicHot,
		"group", p.Cfg.GroupID,
		"keyspace", p.Cfg.CassandraKeyspace,
		"speed_threshold", p.Cfg.SpeedStoppedThresh,
		"history", p.Cfg.HistoryEnabled,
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
					"metric", "worker_a_invalid_skip",
					"count", n,
					"reason", inv.Reason,
					"partition", msg.Partition,
					"offset", msg.Offset,
				)
				break
			}
			p.Log.Error("cassandra write failed; will retry without commit",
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

type invalidError struct {
	Reason string
}

func (e *invalidError) Error() string { return e.Reason }

func (p *HotProcessor) handle(ctx context.Context, raw []byte) error {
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

	prev, exists, err := p.Store.GetLatest(writeCtx, ev.BusID)
	if err != nil {
		return err
	}
	if exists && prev.LastIdemKey == ev.IdemKey {
		p.Log.Info("dedup no-op",
			"bus_id", ev.BusID,
			"idem_key", ev.IdemKey,
		)
		return nil
	}

	now := time.Now().UTC()
	var prevStopped *time.Time
	if exists {
		prevStopped = prev.StoppedSince
	}
	motion := domain.ComputeMotion(ev.SpeedKmh, p.Cfg.SpeedStoppedThresh, prevStopped, now)

	if err := p.Store.UpsertLatest(writeCtx, cassandra.UpsertInput{
		BusID:        ev.BusID,
		Lat:          *ev.Lat,
		Lon:          *ev.Lon,
		SpeedKmh:     ev.SpeedKmh,
		HeadingDeg:   ev.HeadingDeg,
		TS:           ts,
		UpdatedAt:    now,
		MotionStatus: motion.Status,
		StoppedSince: motion.StoppedSince,
		RouteID:      ev.RouteID,
		Source:       ev.Source,
		LastIdemKey:  ev.IdemKey,
	}); err != nil {
		return err
	}

	if p.Cfg.HistoryEnabled {
		if err := p.Store.InsertHistory(writeCtx, cassandra.HistoryInput{
			BusID:    ev.BusID,
			TS:       ts,
			Lat:      *ev.Lat,
			Lon:      *ev.Lon,
			SpeedKmh: ev.SpeedKmh,
			IdemKey:  ev.IdemKey,
		}); err != nil {
			return err
		}
	}

	p.Log.Info("hot upserted",
		"bus_id", ev.BusID,
		"idem_key", ev.IdemKey,
		"motion_status", motion.Status,
	)
	return nil
}
