package sse

import (
	"context"
	"errors"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	zsse "github.com/alexferl/zerohttp/sse"

	"github.com/alicebob/miniredis/v2"
	"github.com/redis/go-redis/v9"
)

func newTestReplayer(t *testing.T, addr string, cfg ...ReplayerConfig) (*Replayer, *redis.Client) {
	t.Helper()
	client := newTestRedisClient(t, addr)
	r := NewReplayer(client, cfg...)
	return r, client
}

func TestReplayer_StoreAndReplay(t *testing.T) {
	mr := miniredis.RunT(t)
	r, _ := newTestReplayer(t, mr.Addr())

	first := r.Store(zsse.Event{Name: "one", Data: []byte("1"), Retry: time.Second})
	second := r.Store(zsse.Event{Name: "two", Data: []byte("2")})
	third := r.Store(zsse.Event{Name: "three", Data: []byte("3")})

	if first.ID == "" || second.ID == "" || third.ID == "" {
		t.Fatalf("Store did not assign IDs: %q %q %q", first.ID, second.ID, third.ID)
	}
	if first.Name != "one" || string(first.Data) != "1" || first.Retry != time.Second {
		t.Fatalf("Store changed the event: %+v", first)
	}

	var replayed []zsse.Event
	count, err := r.Replay("", func(event zsse.Event) error {
		replayed = append(replayed, event)
		return nil
	})
	if err != nil {
		t.Fatalf("Replay: %v", err)
	}
	if count != 3 {
		t.Fatalf("replayed %d events, want 3", count)
	}
	if replayed[0].ID != first.ID || replayed[1].ID != second.ID || replayed[2].ID != third.ID {
		t.Fatalf("replayed IDs = %q %q %q", replayed[0].ID, replayed[1].ID, replayed[2].ID)
	}

	replayed = nil
	count, err = r.Replay(first.ID, func(event zsse.Event) error {
		replayed = append(replayed, event)
		return nil
	})
	if err != nil {
		t.Fatalf("Replay after ID: %v", err)
	}
	if count != 2 || len(replayed) != 2 {
		t.Fatalf("replayed %d events after %q, want 2", count, first.ID)
	}
}

func TestReplayer_MaxLen(t *testing.T) {
	mr := miniredis.RunT(t)
	r, _ := newTestReplayer(t, mr.Addr(), ReplayerConfig{MaxLen: 2})

	r.Store(zsse.Event{Data: []byte("1")})
	r.Store(zsse.Event{Data: []byte("2")})
	r.Store(zsse.Event{Data: []byte("3")})

	count, err := r.Replay("", func(zsse.Event) error { return nil })
	if err != nil {
		t.Fatalf("Replay: %v", err)
	}
	if count != 2 {
		t.Fatalf("replayed %d events, want 2 after max length trimming", count)
	}
}

func TestReplayer_ReplayStopsOnSendError(t *testing.T) {
	mr := miniredis.RunT(t)
	r, _ := newTestReplayer(t, mr.Addr())

	r.Store(zsse.Event{Data: []byte("1")})
	r.Store(zsse.Event{Data: []byte("2")})

	want := errors.New("send failed")
	count, err := r.Replay("", func(zsse.Event) error { return want })
	if !errors.Is(err, want) {
		t.Fatalf("Replay error = %v, want %v", err, want)
	}
	if count != 0 {
		t.Fatalf("count = %d, want 0", count)
	}
}

func TestReplayer_ReplayInvalidID(t *testing.T) {
	mr := miniredis.RunT(t)
	r, _ := newTestReplayer(t, mr.Addr())

	if _, err := r.Replay("not-an-id", func(zsse.Event) error { return nil }); err == nil {
		t.Fatal("Replay accepted an invalid ID")
	}
}

type failXAddClient struct {
	StreamClient
}

func (failXAddClient) XAdd(context.Context, *redis.XAddArgs) *redis.StringCmd {
	return redis.NewStringResult("", errors.New("xadd failed"))
}

func TestReplayer_StoreReportsError(t *testing.T) {
	mr := miniredis.RunT(t)
	errs := make(chan error, 1)
	r := NewReplayer(failXAddClient{StreamClient: newTestRedisClient(t, mr.Addr())}, ReplayerConfig{
		OnError: func(err error) {
			select {
			case errs <- err:
			default:
			}
		},
	})

	event := r.Store(zsse.Event{Data: []byte("1")})
	if event.ID != "" {
		t.Fatalf("Store assigned ID %q on failure", event.ID)
	}

	select {
	case err := <-errs:
		if !strings.Contains(err.Error(), "xadd failed") {
			t.Fatalf("error = %v, want xadd failure", err)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("timed out waiting for store error")
	}
}

func TestReplayer_ReplaySkipsMalformedEntries(t *testing.T) {
	mr := miniredis.RunT(t)
	var decodeErrs atomic.Int32
	r, client := newTestReplayer(t, mr.Addr(), ReplayerConfig{
		OnError: func(error) { decodeErrs.Add(1) },
	})

	ctx := context.Background()
	if err := client.XAdd(ctx, &redis.XAddArgs{
		Stream: DefaultReplayerConfig.StreamKey,
		Values: map[string]any{"event": "not-json"},
	}).Err(); err != nil {
		t.Fatalf("XAdd malformed: %v", err)
	}
	if err := client.XAdd(ctx, &redis.XAddArgs{
		Stream: DefaultReplayerConfig.StreamKey,
		Values: map[string]any{"other": "missing event field"},
	}).Err(); err != nil {
		t.Fatalf("XAdd missing field: %v", err)
	}
	stored := r.Store(zsse.Event{Data: []byte("valid")})

	count, err := r.Replay("", func(zsse.Event) error { return nil })
	if err != nil {
		t.Fatalf("Replay: %v", err)
	}
	if count != 1 {
		t.Fatalf("replayed %d events, want 1 valid event", count)
	}
	if got := decodeErrs.Load(); got != 2 {
		t.Fatalf("reported %d malformed entries, want 2", got)
	}
	if stored.ID == "" {
		t.Fatal("valid event has no ID")
	}
}
