package nats

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/nats-io/nats.go"
	"github.com/rs/zerolog/log"

	"github.com/ravenpair/ravenpair/internal/ports"
	"github.com/ravenpair/ravenpair/pkg/uid"
)

// Bus implements ports.EventBus using NATS JetStream.
type Bus struct {
	nc *nats.Conn
	js nats.JetStreamContext
}

func New(url string) (*Bus, error) {
	nc, err := nats.Connect(url)
	if err != nil {
		return nil, fmt.Errorf("connecting to nats: %w", err)
	}

	js, err := nc.JetStream()
	if err != nil {
		nc.Close()
		return nil, fmt.Errorf("creating jetstream context: %w", err)
	}

	// Ensure stream exists
	_, err = js.AddStream(&nats.StreamConfig{
		Name:     "RAVENPAIR",
		Subjects: []string{"ravenpair.>"},
		Storage:  nats.FileStorage,
		MaxAge:   7 * 24 * time.Hour,
	})
	if err != nil && err != nats.ErrStreamNameAlreadyInUse {
		// Stream may already exist; ignore conflict
		log.Warn().Err(err).Msg("nats: stream setup warning")
	}

	return &Bus{nc: nc, js: js}, nil
}

func (b *Bus) Publish(ctx context.Context, topic string, payload []byte) error {
	subject := "ravenpair." + topic
	_, err := b.js.Publish(subject, payload)
	if err != nil {
		return fmt.Errorf("publishing to %s: %w", topic, err)
	}
	return nil
}

func (b *Bus) Subscribe(ctx context.Context, topic string, handler ports.HandlerFunc) error {
	subject := "ravenpair." + topic
	durableName := "ravenpair-" + strings.ReplaceAll(topic, ".", "_")

	_, err := b.js.Subscribe(subject, func(msg *nats.Msg) {
		m := ports.EventBusMessage{
			ID:        uid.New(),
			Topic:     topic,
			Payload:   msg.Data,
			Timestamp: time.Now(),
		}
		if err := handler(ctx, m); err != nil {
			log.Error().Err(err).Str("topic", topic).Msg("nats handler error")
			msg.Nak()
			return
		}
		msg.Ack()
	}, nats.Durable(durableName), nats.ManualAck())

	if err != nil {
		return fmt.Errorf("subscribing to %s: %w", topic, err)
	}
	return nil
}

func (b *Bus) Close() error {
	b.nc.Close()
	return nil
}
