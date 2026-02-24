package redis

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	goredis "github.com/redis/go-redis/v9"
	"github.com/rs/zerolog/log"

	"github.com/ravenpair/ravenpair/internal/ports"
	"github.com/ravenpair/ravenpair/pkg/uid"
)

// Bus implements ports.EventBus using Redis Streams.
type Bus struct {
	client       *goredis.Client
	streamPrefix string
	consumerGroup string
	consumerName  string
}

func New(addr, streamPrefix string) *Bus {
	client := goredis.NewClient(&goredis.Options{Addr: addr})
	return &Bus{
		client:        client,
		streamPrefix:  streamPrefix,
		consumerGroup: streamPrefix + "-group",
		consumerName:  uid.New(),
	}
}

func (b *Bus) streamKey(topic string) string {
	return b.streamPrefix + "." + topic
}

func (b *Bus) Publish(ctx context.Context, topic string, payload []byte) error {
	key := b.streamKey(topic)
	args := &goredis.XAddArgs{
		Stream: key,
		Values: map[string]any{
			"id":        uid.New(),
			"topic":     topic,
			"payload":   payload,
			"timestamp": time.Now().UTC().Format(time.RFC3339Nano),
		},
	}
	if err := b.client.XAdd(ctx, args).Err(); err != nil {
		return fmt.Errorf("publishing to redis stream %s: %w", key, err)
	}
	return nil
}

func (b *Bus) Subscribe(ctx context.Context, topic string, handler ports.HandlerFunc) error {
	key := b.streamKey(topic)

	// Create consumer group if it doesn't exist
	b.client.XGroupCreateMkStream(ctx, key, b.consumerGroup, "$")

	go func() {
		for {
			select {
			case <-ctx.Done():
				return
			default:
			}

			results, err := b.client.XReadGroup(ctx, &goredis.XReadGroupArgs{
				Group:    b.consumerGroup,
				Consumer: b.consumerName,
				Streams:  []string{key, ">"},
				Count:    10,
				Block:    2 * time.Second,
			}).Result()

			if err != nil {
				if err == goredis.Nil || err == context.DeadlineExceeded {
					continue
				}
				log.Error().Err(err).Str("topic", topic).Msg("redis stream read error")
				continue
			}

			for _, result := range results {
				for _, msg := range result.Messages {
					m := ports.EventBusMessage{
						Topic:   topic,
						Headers: map[string]string{},
					}
					if v, ok := msg.Values["id"].(string); ok {
						m.ID = v
					}
					if v, ok := msg.Values["payload"].(string); ok {
						m.Payload = []byte(v)
					}
					if v, ok := msg.Values["timestamp"].(string); ok {
						t, _ := time.Parse(time.RFC3339Nano, v)
						m.Timestamp = t
					}

					if err := handler(ctx, m); err != nil {
						log.Error().Err(err).Str("topic", topic).Msg("redis handler error")
					} else {
						b.client.XAck(ctx, key, b.consumerGroup, msg.ID)
					}
				}
			}
		}
	}()

	return nil
}

func (b *Bus) Close() error {
	return b.client.Close()
}

// marshalPayload is a helper used by callers to encode event payloads.
func marshalPayload(v any) ([]byte, error) {
	return json.Marshal(v)
}
