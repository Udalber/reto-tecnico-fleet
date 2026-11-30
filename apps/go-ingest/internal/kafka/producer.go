package kafka

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	kafkago "github.com/segmentio/kafka-go"
)

// FanOutProducer writes the same payload to HOT and ANALYTICS topics.
type FanOutProducer struct {
	hot       *kafkago.Writer
	analytics *kafkago.Writer
	timeout   time.Duration
	log       *slog.Logger
}

func NewFanOutProducer(brokers []string, topicHot, topicAnalytics string, timeout time.Duration, log *slog.Logger) *FanOutProducer {
	if log == nil {
		log = slog.Default()
	}
	return &FanOutProducer{
		hot:       newWriter(brokers, topicHot),
		analytics: newWriter(brokers, topicAnalytics),
		timeout:   timeout,
		log:       log,
	}
}

func newWriter(brokers []string, topic string) *kafkago.Writer {
	return &kafkago.Writer{
		Addr:         kafkago.TCP(brokers...),
		Topic:        topic,
		Balancer:     &kafkago.Hash{},
		RequiredAcks: kafkago.RequireOne,
		Async:        false,
		BatchSize:    1,
		BatchTimeout: 10 * time.Millisecond,
	}
}

// ProduceBoth publishes key=bus_id and the same JSON value to both topics.
// MVP policy (SPEC-20-02): both must succeed.
func (p *FanOutProducer) ProduceBoth(ctx context.Context, busID string, payload []byte) error {
	ctx, cancel := context.WithTimeout(ctx, p.timeout)
	defer cancel()

	msg := kafkago.Message{
		Key:   []byte(busID),
		Value: payload,
		Time:  time.Now().UTC(),
	}

	if err := p.hot.WriteMessages(ctx, msg); err != nil {
		return fmt.Errorf("produce hot: %w", err)
	}
	if err := p.analytics.WriteMessages(ctx, msg); err != nil {
		return fmt.Errorf("produce analytics: %w", err)
	}
	return nil
}

func (p *FanOutProducer) Close() error {
	var first error
	if err := p.hot.Close(); err != nil {
		first = err
		p.log.Error("close hot writer", "err", err)
	}
	if err := p.analytics.Close(); err != nil {
		if first == nil {
			first = err
		}
		p.log.Error("close analytics writer", "err", err)
	}
	return first
}
