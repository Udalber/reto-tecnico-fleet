package publish

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/anudr/reto_tecnico/apps/montecarlo/internal/sim"
	kafkago "github.com/segmentio/kafka-go"
)

// KafkaPublisher produces the same JSON to HOT + ANALYTICS (modo B / lab).
type KafkaPublisher struct {
	hot       *kafkago.Writer
	analytics *kafkago.Writer
	timeout   time.Duration
}

func NewKafkaPublisher(brokers []string, topicHot, topicAnalytics string) *KafkaPublisher {
	return &KafkaPublisher{
		hot:       newWriter(brokers, topicHot),
		analytics: newWriter(brokers, topicAnalytics),
		timeout:   5 * time.Second,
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

func (p *KafkaPublisher) Publish(ctx context.Context, ev sim.Event) error {
	payload, err := json.Marshal(ev)
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(ctx, p.timeout)
	defer cancel()

	msg := kafkago.Message{
		Key:   []byte(ev.BusID),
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

func (p *KafkaPublisher) Close() error {
	var first error
	if err := p.hot.Close(); err != nil {
		first = err
	}
	if err := p.analytics.Close(); err != nil && first == nil {
		first = err
	}
	return first
}

// SplitBrokers parses comma-separated broker list.
func SplitBrokers(s string) []string {
	parts := strings.Split(s, ",")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p != "" {
			out = append(out, p)
		}
	}
	return out
}
