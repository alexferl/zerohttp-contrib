//go:build integration

package sse

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/alexferl/zerohttp/httpx"
	zsse "github.com/alexferl/zerohttp/sse"
)

// soakDuration returns how long the churn soak runs. CI uses the default; set
// SSE_REDIS_SOAK_DURATION to run it longer locally.
func soakDuration(t *testing.T) time.Duration {
	t.Helper()
	const defaultDuration = 3 * time.Second
	value := os.Getenv("SSE_REDIS_SOAK_DURATION")
	if value == "" {
		return defaultDuration
	}
	duration, err := time.ParseDuration(value)
	if err != nil || duration <= 0 {
		t.Fatalf("SSE_REDIS_SOAK_DURATION = %q, want a positive duration", value)
	}
	return duration
}

// TestIntegration_SoakChurn continuously registers, subscribes, broadcasts,
// replays, unsubscribes, and unregisters connections against real Redis. It is
// a race-detector and lifecycle-leak check rather than a benchmark.
func TestIntegration_SoakChurn(t *testing.T) {
	client := newIntegrationClient(t)
	prefix := integrationKey("soak") + ":"
	b := newIntegrationBroadcaster(t, client, "soak", prefix)
	replayer := NewReplayer(client, ReplayerConfig{
		StreamKey: integrationKey("soak-events"),
		Topic:     "soak",
		MaxLen:    -1,
	})
	t.Cleanup(func() { _ = client.Del(context.Background(), replayer.key).Err() })

	duration := soakDuration(t)
	t.Logf("soak duration: %v", duration)
	ctx, cancel := context.WithTimeout(context.Background(), duration)
	defer cancel()

	topics := []string{"soak-a", "soak-b", "soak-c"}
	const workers = 6

	var wg sync.WaitGroup
	var operations atomic.Int64
	errs := make(chan error, workers)
	for worker := range workers {
		wg.Add(1)
		go func(worker int) {
			defer wg.Done()
			for i := 1; ctx.Err() == nil; i++ {
				operations.Add(1)
				topic := topics[(worker+i)%len(topics)]
				rec := newSyncRecorder()
				req := httptest.NewRequest(http.MethodGet, "/events", nil)
				conn, err := zsse.New(rec, req)
				if err != nil {
					errs <- err
					return
				}

				b.Register(ctx, conn)
				b.Subscribe(ctx, conn, topic)
				event := zsse.Event{
					Name: topic,
					Data: []byte(fmt.Sprintf("worker=%d seq=%d", worker, i)),
				}
				b.BroadcastTo(ctx, topic, event)
				b.Broadcast(ctx, event)

				if i%10 == 0 {
					stored := replayer.Store(event)
					replayReq := httptest.NewRequest(http.MethodGet, "/events", nil)
					replayReq.Header.Set(httpx.HeaderLastEventId, stored.ID)
					replayRec := newSyncRecorder()
					stream, err := b.WithReplay(replayRec, replayReq, replayer, topic)
					if err != nil {
						errs <- err
						_ = conn.Close()
						return
					}
					b.Unregister(ctx, stream)
					_ = stream.Close()
				}

				b.Unsubscribe(ctx, conn, topic)
				b.Unregister(ctx, conn)
				_ = conn.Close()
			}
		}(worker)
	}
	wg.Wait()
	close(errs)
	for err := range errs {
		if err != nil && !errors.Is(err, context.Canceled) {
			t.Fatalf("soak worker: %v", err)
		}
	}

	waitFor(t, 5*time.Second, func() bool {
		b.mu.Lock()
		defer b.mu.Unlock()
		return len(b.conns) == 0 && len(b.held) == 0 &&
			len(b.topicSubs) == 0 && len(b.subRetries) == 0
	}, "soak cleanup to leave no local state")

	for _, topic := range topics {
		waitFor(t, 5*time.Second, func() bool {
			counts, err := client.PubSubNumSub(context.Background(), b.channel(topic)).Result()
			if err != nil {
				return false
			}
			return counts[b.channel(topic)] == 0
		}, "soak cleanup to release Redis subscription "+topic)
	}

	stats := b.Stats()
	t.Logf("soak result: duration=%v operations=%d published=%d publish_errors=%d dropped=%d replay_overflows=%d channel_closes=%d",
		duration, operations.Load(), stats.Published, stats.PublishErrors,
		stats.Dropped, stats.ReplayOverflows, stats.ChannelCloses)
}
