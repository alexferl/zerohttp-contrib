package sse

import (
	"context"
	"encoding/json"
	"fmt"

	zsse "github.com/alexferl/zerohttp/sse"

	"github.com/redis/go-redis/v9"
)

// StreamClient is the subset of Redis Streams operations used by Replayer. It
// accepts *redis.Client, *redis.ClusterClient, and redis.UniversalClient.
type StreamClient interface {
	XAdd(ctx context.Context, a *redis.XAddArgs) *redis.StringCmd
	XRange(ctx context.Context, stream, start, stop string) *redis.XMessageSliceCmd
}

var (
	_ StreamClient = (*redis.Client)(nil)
	_ StreamClient = (*redis.ClusterClient)(nil)
	_ StreamClient = redis.UniversalClient(nil)
)

// ReplayerConfig configures a Replayer.
type ReplayerConfig struct {
	// StreamKey is the Redis Stream that holds events.
	// Default: "sse:events".
	StreamKey string

	// MaxLen bounds the stream length using approximate trimming.
	// Zero uses the default. Set a small value to bound memory use.
	// Default: 1000.
	MaxLen int64

	// OnError is called when Store cannot persist an event. Replay returns its
	// errors to the caller instead. Calls may come from multiple goroutines.
	OnError func(error)
}

// DefaultReplayerConfig is the default configuration for Replayer.
var DefaultReplayerConfig = ReplayerConfig{
	StreamKey: "sse:events",
	MaxLen:    1000,
}

// Replayer implements sse.Replayer using Redis Streams. Events stored here are
// shared across instances, so any instance can replay a reconnecting client's
// missed events.
type Replayer struct {
	client  StreamClient
	key     string
	maxLen  int64
	onError func(error)
}

var _ zsse.Replayer = (*Replayer)(nil)

const eventField = "event"

// NewReplayer creates a Redis Streams replayer.
func NewReplayer(client StreamClient, cfg ...ReplayerConfig) *Replayer {
	c := DefaultReplayerConfig
	if len(cfg) > 0 {
		user := cfg[0]
		if user.StreamKey != "" {
			c.StreamKey = user.StreamKey
		}
		if user.MaxLen > 0 {
			c.MaxLen = user.MaxLen
		}
		if user.OnError != nil {
			c.OnError = user.OnError
		}
	}
	return &Replayer{
		client:  client,
		key:     c.StreamKey,
		maxLen:  c.MaxLen,
		onError: c.OnError,
	}
}

// Store saves an event to the Redis Stream and returns it with the Redis
// Stream ID assigned. The ID is suitable for use as sse.Event.ID, so clients
// can send it back in Last-Event-ID.
//
// Store cannot return an error because sse.Replayer does not allow one. When
// persistence fails, Store reports through OnError and returns the event
// unchanged.
func (r *Replayer) Store(event zsse.Event) zsse.Event {
	payload, err := json.Marshal(event)
	if err != nil {
		r.report(fmt.Errorf("sse/redis: marshal event: %w", err))
		return event
	}

	args := &redis.XAddArgs{
		Stream: r.key,
		Values: map[string]any{eventField: payload},
	}
	if r.maxLen > 0 {
		args.MaxLen = r.maxLen
		args.Approx = true
	}

	id, err := r.client.XAdd(context.Background(), args).Result()
	if err != nil {
		r.report(fmt.Errorf("sse/redis: store event: %w", err))
		return event
	}
	event.ID = id
	return event
}

// Replay sends every event after afterID to send in stream order. An empty
// afterID replays from the beginning of the stream.
func (r *Replayer) Replay(afterID string, send func(zsse.Event) error) (int, error) {
	start := "-"
	if afterID != "" {
		start = afterID
	}

	messages, err := r.client.XRange(context.Background(), r.key, start, "+").Result()
	if err != nil {
		return 0, fmt.Errorf("sse/redis: replay range: %w", err)
	}

	count := 0
	for _, msg := range messages {
		if msg.ID == afterID {
			continue
		}

		raw, ok := msg.Values[eventField].(string)
		if !ok {
			r.report(fmt.Errorf("sse/redis: replay entry %q missing %q field", msg.ID, eventField))
			continue
		}

		var event zsse.Event
		if err := json.Unmarshal([]byte(raw), &event); err != nil {
			r.report(fmt.Errorf("sse/redis: decode replay entry %q: %w", msg.ID, err))
			continue
		}
		event.ID = msg.ID

		if err := send(event); err != nil {
			return count, err
		}
		count++
	}
	return count, nil
}

func (r *Replayer) report(err error) {
	if err == nil || r.onError == nil {
		return
	}
	r.onError(err)
}
