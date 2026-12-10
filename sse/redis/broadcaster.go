package sse

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"sync"
	"time"

	zsse "github.com/alexferl/zerohttp/sse"

	"github.com/redis/go-redis/v9"
)

// Client is the subset of Redis operations used by Broadcaster. It accepts
// *redis.Client, *redis.ClusterClient, and redis.UniversalClient.
type Client interface {
	Publish(ctx context.Context, channel string, message any) *redis.IntCmd
	Subscribe(ctx context.Context, channels ...string) *redis.PubSub
}

var (
	_ Client = (*redis.Client)(nil)
	_ Client = (*redis.ClusterClient)(nil)
	_ Client = redis.UniversalClient(nil)
)

// Config configures a Broadcaster.
type Config struct {
	// ChannelPrefix is prepended to Redis Pub/Sub channel names.
	// Default: "sse:".
	ChannelPrefix string

	// InstanceID identifies this process in published messages. Broadcasters
	// skip messages carrying their own ID to avoid delivering an event twice.
	// Default: a random 128-bit hex string.
	InstanceID string

	// OnError is called for asynchronous errors, such as a failed publish, a
	// malformed message, or a failed channel subscription. Calls may come from
	// multiple goroutines. Default: errors are dropped.
	OnError func(error)
}

// DefaultConfig is the default configuration for Broadcaster.
var DefaultConfig = Config{
	ChannelPrefix: "sse:",
}

// wireMessage is the payload published to Redis.
type wireMessage struct {
	InstanceID string     `json:"instance_id"`
	Topic      string     `json:"topic"`
	Event      zsse.Event `json:"event"`
}

// Broadcaster implements sse.Broadcaster using Redis Pub/Sub for cross-instance
// delivery. The embedded hub handles local connections.
type Broadcaster struct {
	*zsse.Hub

	client     Client
	pubsub     *redis.PubSub
	prefix     string
	instanceID string
	onError    func(error)

	ctx    context.Context
	cancel context.CancelFunc
	done   chan struct{}

	mu         sync.Mutex
	closed     bool
	topicSubs  map[string]int
	connTopics map[*zsse.SSE]map[string]struct{}
	closeOnce  sync.Once
}

var _ zsse.Broadcaster = (*Broadcaster)(nil)

// New creates a Redis-backed broadcaster and starts its subscriber goroutine.
// The caller owns client and must close it separately.
func New(client Client, cfg ...Config) *Broadcaster {
	c := DefaultConfig
	if len(cfg) > 0 {
		user := cfg[0]
		if user.ChannelPrefix != "" {
			c.ChannelPrefix = user.ChannelPrefix
		}
		if user.InstanceID != "" {
			c.InstanceID = user.InstanceID
		}
		if user.OnError != nil {
			c.OnError = user.OnError
		}
	}
	if c.InstanceID == "" {
		c.InstanceID = newInstanceID()
	}

	ctx, cancel := context.WithCancel(context.Background())
	b := &Broadcaster{
		Hub:        zsse.NewHub(),
		client:     client,
		prefix:     c.ChannelPrefix,
		instanceID: c.InstanceID,
		onError:    c.OnError,
		ctx:        ctx,
		cancel:     cancel,
		done:       make(chan struct{}),
		topicSubs:  make(map[string]int),
		connTopics: make(map[*zsse.SSE]map[string]struct{}),
	}
	pubsub := client.Subscribe(ctx, b.channel(""))
	b.pubsub = pubsub
	go b.run(pubsub)
	return b
}

// Register adds a connection to the local hub.
func (b *Broadcaster) Register(ctx context.Context, s *zsse.SSE) {
	b.Hub.Register(ctx, s)
}

// Unregister removes a connection from the local hub and releases any Redis
// topic subscriptions that only existed for it.
func (b *Broadcaster) Unregister(ctx context.Context, s *zsse.SSE) {
	b.Hub.Unregister(ctx, s)

	b.mu.Lock()
	topics := b.connTopics[s]
	delete(b.connTopics, s)
	var channels []string
	for topic := range topics {
		b.topicSubs[topic]--
		if b.topicSubs[topic] <= 0 {
			delete(b.topicSubs, topic)
			channels = append(channels, b.channel(topic))
		}
	}
	pubsub := b.pubsub
	b.mu.Unlock()

	if len(channels) > 0 && pubsub != nil {
		if err := pubsub.Unsubscribe(b.ctx, channels...); err != nil {
			b.report(fmt.Errorf("sse/redis: unsubscribe on unregister: %w", err))
		}
	}
}

// Subscribe adds a connection to a local topic and, for the first local
// subscriber, to the topic's Redis channel.
func (b *Broadcaster) Subscribe(ctx context.Context, s *zsse.SSE, topic string) {
	b.Hub.Subscribe(ctx, s, topic)
	if topic == "" {
		return
	}

	b.mu.Lock()
	if b.closed {
		b.mu.Unlock()
		return
	}
	topics := b.connTopics[s]
	if topics == nil {
		topics = make(map[string]struct{})
		b.connTopics[s] = topics
	}
	if _, ok := topics[topic]; ok {
		b.mu.Unlock()
		return
	}
	topics[topic] = struct{}{}
	b.topicSubs[topic]++
	first := b.topicSubs[topic] == 1
	pubsub := b.pubsub
	b.mu.Unlock()

	if first && pubsub != nil {
		if err := pubsub.Subscribe(b.ctx, b.channel(topic)); err != nil {
			b.report(fmt.Errorf("sse/redis: subscribe %q: %w", topic, err))
		}
	}
}

// Unsubscribe removes a connection from a local topic and releases the Redis
// channel when no local subscribers remain. Duplicate subscribes are ignored,
// so an unmatched unsubscribe does not underflow the topic count.
func (b *Broadcaster) Unsubscribe(ctx context.Context, s *zsse.SSE, topic string) {
	b.Hub.Unsubscribe(ctx, s, topic)
	if topic == "" {
		return
	}

	b.mu.Lock()
	topics := b.connTopics[s]
	if topics == nil {
		b.mu.Unlock()
		return
	}
	if _, ok := topics[topic]; !ok {
		b.mu.Unlock()
		return
	}
	delete(topics, topic)
	if len(topics) == 0 {
		delete(b.connTopics, s)
	}
	b.topicSubs[topic]--
	last := b.topicSubs[topic] <= 0
	if last {
		delete(b.topicSubs, topic)
	}
	pubsub := b.pubsub
	b.mu.Unlock()

	if last && pubsub != nil {
		if err := pubsub.Unsubscribe(b.ctx, b.channel(topic)); err != nil {
			b.report(fmt.Errorf("sse/redis: unsubscribe %q: %w", topic, err))
		}
	}
}

// Broadcast sends an event to all local connections and publishes it for the
// other instances.
func (b *Broadcaster) Broadcast(ctx context.Context, event zsse.Event) {
	b.Hub.Broadcast(ctx, event)
	b.publish(ctx, "", event)
}

// BroadcastTo sends an event to local subscribers of topic and publishes it
// for the other instances.
func (b *Broadcaster) BroadcastTo(ctx context.Context, topic string, event zsse.Event) {
	b.Hub.BroadcastTo(ctx, topic, event)
	b.publish(ctx, topic, event)
}

// ConnectionCount returns the number of local connections.
func (b *Broadcaster) ConnectionCount() int {
	return b.Hub.ConnectionCount()
}

// TopicCount returns the number of local connections subscribed to topic.
func (b *Broadcaster) TopicCount(topic string) int {
	return b.Hub.TopicCount(topic)
}

// Close stops the subscriber goroutine and closes the PubSub connection. It is
// safe to call more than once. Close does not close the Redis client.
func (b *Broadcaster) Close() error {
	var err error
	b.closeOnce.Do(func() {
		b.mu.Lock()
		b.closed = true
		pubsub := b.pubsub
		b.pubsub = nil
		b.cancel()
		b.mu.Unlock()

		if pubsub != nil {
			if closeErr := pubsub.Close(); !errors.Is(closeErr, redis.ErrClosed) {
				err = closeErr
			}
		}
		<-b.done
	})
	return err
}

// channel returns the Redis channel for a topic. The empty topic uses the
// global channel.
func (b *Broadcaster) channel(topic string) string {
	return b.prefix + topic
}

func (b *Broadcaster) publish(ctx context.Context, topic string, event zsse.Event) {
	data, err := json.Marshal(wireMessage{
		InstanceID: b.instanceID,
		Topic:      topic,
		Event:      event,
	})
	if err != nil {
		b.report(fmt.Errorf("sse/redis: marshal event: %w", err))
		return
	}
	if err := b.client.Publish(ctx, b.channel(topic), data).Err(); err != nil {
		b.report(fmt.Errorf("sse/redis: publish to %q: %w", b.channel(topic), err))
	}
}

func (b *Broadcaster) run(pubsub *redis.PubSub) {
	defer close(b.done)
	ch := pubsub.Channel()
	for {
		select {
		case <-b.ctx.Done():
			return
		case msg, ok := <-ch:
			if !ok {
				return
			}
			b.handle(msg)
		}
	}
}

func (b *Broadcaster) handle(msg *redis.Message) {
	var m wireMessage
	if err := json.Unmarshal([]byte(msg.Payload), &m); err != nil {
		b.report(fmt.Errorf("sse/redis: decode message on %q: %w", msg.Channel, err))
		return
	}
	if m.InstanceID == b.instanceID {
		return
	}
	if m.Topic != "" {
		b.Hub.BroadcastTo(b.ctx, m.Topic, m.Event)
	} else {
		b.Hub.Broadcast(b.ctx, m.Event)
	}
}

func (b *Broadcaster) report(err error) {
	if err == nil || b.onError == nil {
		return
	}
	b.onError(err)
}

func newInstanceID() string {
	var buf [16]byte
	if _, err := rand.Read(buf[:]); err != nil {
		return fmt.Sprintf("sse-%d", time.Now().UnixNano())
	}
	return hex.EncodeToString(buf[:])
}
