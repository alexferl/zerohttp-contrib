package sse

import (
	"bytes"
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	zsse "github.com/alexferl/zerohttp/sse"

	"github.com/alicebob/miniredis/v2"
	"github.com/redis/go-redis/v9"
)

func newTestRedisClient(t *testing.T, addr string) *redis.Client {
	t.Helper()
	client := redis.NewClient(&redis.Options{Addr: addr})
	t.Cleanup(func() { _ = client.Close() })
	return client
}

func newTestBroadcaster(t *testing.T, client Client, cfg ...Config) *Broadcaster {
	t.Helper()
	b := New(client, cfg...)
	t.Cleanup(func() { _ = b.Close() })
	return b
}

// syncRecorder is a ResponseWriter whose body can be read while the SSE
// broadcaster writes to it.
type syncRecorder struct {
	mu     sync.Mutex
	header http.Header
	body   bytes.Buffer
	status int
}

func newSyncRecorder() *syncRecorder {
	return &syncRecorder{header: make(http.Header)}
}

func (r *syncRecorder) Header() http.Header { return r.header }

func (r *syncRecorder) WriteHeader(status int) {
	r.mu.Lock()
	r.status = status
	r.mu.Unlock()
}

func (r *syncRecorder) Write(p []byte) (int, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.body.Write(p)
}

func (r *syncRecorder) Flush() {}

func (r *syncRecorder) BodyString() string {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.body.String()
}

func newTestConnection(t *testing.T) (*zsse.SSE, *syncRecorder) {
	t.Helper()
	rec := newSyncRecorder()
	req := httptest.NewRequest(http.MethodGet, "/events", nil)
	conn, err := zsse.New(rec, req)
	if err != nil {
		t.Fatalf("sse.New: %v", err)
	}
	t.Cleanup(func() { _ = conn.Close() })
	return conn, rec
}

func waitFor(t *testing.T, timeout time.Duration, cond func() bool, msg string) {
	t.Helper()
	deadline := time.Now().Add(timeout)
	for time.Now().Before(deadline) {
		if cond() {
			return
		}
		time.Sleep(5 * time.Millisecond)
	}
	t.Fatalf("timed out: %s", msg)
}

func waitForSubscribers(t *testing.T, mr *miniredis.Miniredis, channel string, want int) {
	t.Helper()
	waitFor(t, 2*time.Second, func() bool {
		return mr.PubSubNumSub(channel)[channel] == want
	}, "waiting for redis subscribers on "+channel)
}

func TestNew_Defaults(t *testing.T) {
	mr := miniredis.RunT(t)
	b := newTestBroadcaster(t, newTestRedisClient(t, mr.Addr()))

	if b.prefix != DefaultConfig.ChannelPrefix {
		t.Fatalf("prefix = %q, want %q", b.prefix, DefaultConfig.ChannelPrefix)
	}
	if b.instanceID == "" {
		t.Fatal("instance ID is empty")
	}
	waitForSubscribers(t, mr, b.channel(""), 1)
}

func TestNew_ConfigOverrides(t *testing.T) {
	mr := miniredis.RunT(t)
	b := newTestBroadcaster(t, newTestRedisClient(t, mr.Addr()), Config{
		ChannelPrefix: "custom:",
		InstanceID:    "instance-1",
	})

	if b.prefix != "custom:" {
		t.Fatalf("prefix = %q, want custom:", b.prefix)
	}
	if b.instanceID != "instance-1" {
		t.Fatalf("instance ID = %q, want instance-1", b.instanceID)
	}
	waitForSubscribers(t, mr, b.channel(""), 1)
}

func TestBroadcastTo_CrossInstance(t *testing.T) {
	mr := miniredis.RunT(t)
	a := newTestBroadcaster(t, newTestRedisClient(t, mr.Addr()), Config{InstanceID: "a"})
	b := newTestBroadcaster(t, newTestRedisClient(t, mr.Addr()), Config{InstanceID: "b"})

	conn, rec := newTestConnection(t)
	b.Register(context.Background(), conn)
	b.Subscribe(context.Background(), conn, "news")
	waitForSubscribers(t, mr, b.channel("news"), 1)

	a.BroadcastTo(context.Background(), "news", zsse.Event{
		Name: "news",
		Data: []byte("hello"),
	})

	waitFor(t, 2*time.Second, func() bool {
		return strings.Contains(rec.BodyString(), "data: hello")
	}, "remote event delivery")
}

func TestBroadcast_CrossInstance(t *testing.T) {
	mr := miniredis.RunT(t)
	a := newTestBroadcaster(t, newTestRedisClient(t, mr.Addr()), Config{InstanceID: "a"})
	b := newTestBroadcaster(t, newTestRedisClient(t, mr.Addr()), Config{InstanceID: "b"})

	conn, rec := newTestConnection(t)
	b.Register(context.Background(), conn)

	a.Broadcast(context.Background(), zsse.Event{
		Name: "all",
		Data: []byte("everyone"),
	})

	waitFor(t, 2*time.Second, func() bool {
		return strings.Contains(rec.BodyString(), "data: everyone")
	}, "remote global broadcast delivery")
}

func TestBroadcastTo_SelfDeliveryIsNotDuplicated(t *testing.T) {
	mr := miniredis.RunT(t)
	b := newTestBroadcaster(t, newTestRedisClient(t, mr.Addr()), Config{InstanceID: "self"})

	conn, rec := newTestConnection(t)
	b.Register(context.Background(), conn)
	b.Subscribe(context.Background(), conn, "news")
	waitForSubscribers(t, mr, b.channel("news"), 1)

	b.BroadcastTo(context.Background(), "news", zsse.Event{
		Name: "news",
		Data: []byte("once"),
	})

	waitFor(t, 2*time.Second, func() bool {
		return strings.Contains(rec.BodyString(), "data: once")
	}, "local event delivery")

	// Allow any Redis echo to arrive before checking that it was skipped.
	time.Sleep(100 * time.Millisecond)
	if got := strings.Count(rec.BodyString(), "data: once"); got != 1 {
		t.Fatalf("event delivered %d times, want 1", got)
	}
}

func TestSubscribe_DuplicateIsIdempotent(t *testing.T) {
	mr := miniredis.RunT(t)
	b := newTestBroadcaster(t, newTestRedisClient(t, mr.Addr()), Config{InstanceID: "b"})

	conn, _ := newTestConnection(t)
	b.Register(context.Background(), conn)
	b.Subscribe(context.Background(), conn, "dup")
	b.Subscribe(context.Background(), conn, "dup")

	if got := b.TopicCount("dup"); got != 1 {
		t.Fatalf("local topic count = %d, want 1", got)
	}
	if got := b.topicSubs["dup"]; got != 1 {
		t.Fatalf("redis topic refcount = %d, want 1", got)
	}
	waitForSubscribers(t, mr, b.channel("dup"), 1)

	// The local hub stores topic membership as a set, so one unsubscribe
	// removes the connection even after duplicate subscribes.
	b.Unsubscribe(context.Background(), conn, "dup")
	if _, ok := b.topicSubs["dup"]; ok {
		t.Fatal("redis topic refcount was not removed")
	}
	if got := b.TopicCount("dup"); got != 0 {
		t.Fatalf("local topic count after unsubscribe = %d, want 0", got)
	}
	waitForSubscribers(t, mr, b.channel("dup"), 0)

	// A second unsubscribe is a no-op and must not underflow anything.
	b.Unsubscribe(context.Background(), conn, "dup")
	if len(b.topicSubs) != 0 {
		t.Fatalf("topic refcounts = %v, want empty", b.topicSubs)
	}
}

func TestUnsubscribe_UnknownTopicDoesNotUnderflow(t *testing.T) {
	mr := miniredis.RunT(t)
	b := newTestBroadcaster(t, newTestRedisClient(t, mr.Addr()))

	conn, _ := newTestConnection(t)
	b.Unsubscribe(context.Background(), conn, "missing")
	b.Unregister(context.Background(), conn)

	if len(b.topicSubs) != 0 {
		t.Fatalf("topic refcounts = %v, want empty", b.topicSubs)
	}
	if len(b.connTopics) != 0 {
		t.Fatalf("connection topics = %v, want empty", b.connTopics)
	}
}

func TestUnregister_CleansTopicSubscriptions(t *testing.T) {
	mr := miniredis.RunT(t)
	b := newTestBroadcaster(t, newTestRedisClient(t, mr.Addr()))

	conn, _ := newTestConnection(t)
	b.Register(context.Background(), conn)
	b.Subscribe(context.Background(), conn, "one")
	b.Subscribe(context.Background(), conn, "two")
	waitForSubscribers(t, mr, b.channel("one"), 1)
	waitForSubscribers(t, mr, b.channel("two"), 1)

	b.Unregister(context.Background(), conn)

	if got := b.TopicCount("one"); got != 0 {
		t.Fatalf("local topic count = %d, want 0", got)
	}
	if len(b.connTopics) != 0 {
		t.Fatalf("connection topics = %v, want empty", b.connTopics)
	}
	waitForSubscribers(t, mr, b.channel("one"), 0)
	waitForSubscribers(t, mr, b.channel("two"), 0)
}

func TestConnectionCount(t *testing.T) {
	mr := miniredis.RunT(t)
	b := newTestBroadcaster(t, newTestRedisClient(t, mr.Addr()))

	one, _ := newTestConnection(t)
	two, _ := newTestConnection(t)
	b.Register(context.Background(), one)
	b.Register(context.Background(), two)

	if got := b.ConnectionCount(); got != 2 {
		t.Fatalf("ConnectionCount = %d, want 2", got)
	}
}

func TestSubscribeEmptyTopicIsLocalOnly(t *testing.T) {
	mr := miniredis.RunT(t)
	b := newTestBroadcaster(t, newTestRedisClient(t, mr.Addr()))
	conn, _ := newTestConnection(t)

	b.Subscribe(context.Background(), conn, "")
	if got := b.TopicCount(""); got != 1 {
		t.Fatalf("local topic count = %d, want 1", got)
	}
	if len(b.connTopics) != 0 || len(b.topicSubs) != 0 {
		t.Fatal("empty topic was tracked for Redis")
	}

	b.Unsubscribe(context.Background(), conn, "")
	if got := b.TopicCount(""); got != 0 {
		t.Fatalf("local topic count after unsubscribe = %d, want 0", got)
	}
}

func TestSubscribeAfterCloseIsLocalOnly(t *testing.T) {
	mr := miniredis.RunT(t)
	b := New(newTestRedisClient(t, mr.Addr()))
	if err := b.Close(); err != nil {
		t.Fatalf("Close: %v", err)
	}

	conn, _ := newTestConnection(t)
	b.Subscribe(context.Background(), conn, "after")
	if got := b.TopicCount("after"); got != 1 {
		t.Fatalf("local topic count = %d, want 1", got)
	}
	if len(b.connTopics) != 0 || len(b.topicSubs) != 0 {
		t.Fatal("subscription was tracked after Close")
	}
}

func TestUnsubscribeUntrackedTopic(t *testing.T) {
	mr := miniredis.RunT(t)
	b := newTestBroadcaster(t, newTestRedisClient(t, mr.Addr()))
	conn, _ := newTestConnection(t)
	b.Subscribe(context.Background(), conn, "known")

	b.Unsubscribe(context.Background(), conn, "other")

	if got := b.TopicCount("known"); got != 1 {
		t.Fatalf("local topic count = %d, want 1", got)
	}
	if got := b.topicSubs["known"]; got != 1 {
		t.Fatalf("redis topic refcount = %d, want 1", got)
	}
}

func TestReport(t *testing.T) {
	b := &Broadcaster{}
	b.report(nil)
	b.report(errors.New("ignored"))

	var got error
	b.onError = func(err error) { got = err }
	want := errors.New("reported")
	b.report(want)
	if got != want {
		t.Fatalf("reported error = %v, want %v", got, want)
	}
}

func TestRun_ExitsWhenSubscriptionCloses(t *testing.T) {
	mr := miniredis.RunT(t)
	b := New(newTestRedisClient(t, mr.Addr()))

	if err := b.pubsub.Close(); err != nil {
		t.Fatalf("PubSub.Close: %v", err)
	}
	select {
	case <-b.done:
	case <-time.After(2 * time.Second):
		t.Fatal("subscriber goroutine did not exit after PubSub close")
	}
	if err := b.Close(); err != nil {
		t.Fatalf("Close: %v", err)
	}
}

func TestSubscriptionErrorsAreReported(t *testing.T) {
	mr := miniredis.RunT(t)
	var errs atomic.Int32
	b := New(newTestRedisClient(t, mr.Addr()), Config{
		OnError: func(error) { errs.Add(1) },
	})
	t.Cleanup(func() { _ = b.Close() })

	conn, _ := newTestConnection(t)
	b.Register(context.Background(), conn)

	// Closing the PubSub makes subsequent subscribe and unsubscribe calls
	// fail, exercising the error-reporting branches.
	if err := b.pubsub.Close(); err != nil {
		t.Fatalf("PubSub.Close: %v", err)
	}
	<-b.done

	b.Subscribe(context.Background(), conn, "x")
	b.Unsubscribe(context.Background(), conn, "x")
	b.Subscribe(context.Background(), conn, "y")
	b.Unregister(context.Background(), conn)

	waitFor(t, 2*time.Second, func() bool {
		return errs.Load() >= 4
	}, "subscription errors to be reported")
}

func TestClose_IsIdempotent(t *testing.T) {
	mr := miniredis.RunT(t)
	b := New(newTestRedisClient(t, mr.Addr()))

	if err := b.Close(); err != nil {
		t.Fatalf("first Close: %v", err)
	}
	if err := b.Close(); err != nil {
		t.Fatalf("second Close: %v", err)
	}
	select {
	case <-b.done:
	default:
		t.Fatal("subscriber goroutine did not exit")
	}
}

type failPublishClient struct {
	Client
}

func (failPublishClient) Publish(context.Context, string, any) *redis.IntCmd {
	return redis.NewIntResult(0, errors.New("publish failed"))
}

func TestBroadcast_ReportsPublishError(t *testing.T) {
	mr := miniredis.RunT(t)
	errs := make(chan error, 1)
	b := newTestBroadcaster(t,
		failPublishClient{Client: newTestRedisClient(t, mr.Addr())},
		Config{OnError: func(err error) {
			select {
			case errs <- err:
			default:
			}
		}},
	)

	b.Broadcast(context.Background(), zsse.Event{Data: []byte("hello")})

	select {
	case err := <-errs:
		if !strings.Contains(err.Error(), "publish failed") {
			t.Fatalf("error = %v, want publish failure", err)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("timed out waiting for publish error")
	}
}

func TestHandle_ReportsMalformedMessage(t *testing.T) {
	mr := miniredis.RunT(t)
	client := newTestRedisClient(t, mr.Addr())
	errs := make(chan error, 1)
	b := newTestBroadcaster(t, client, Config{
		InstanceID: "b",
		OnError: func(err error) {
			select {
			case errs <- err:
			default:
			}
		},
	})
	waitForSubscribers(t, mr, b.channel(""), 1)

	if err := client.Publish(context.Background(), b.channel(""), "not-json").Err(); err != nil {
		t.Fatalf("Publish: %v", err)
	}

	select {
	case err := <-errs:
		if !strings.Contains(err.Error(), "decode message") {
			t.Fatalf("error = %v, want decode error", err)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("timed out waiting for decode error")
	}
}
