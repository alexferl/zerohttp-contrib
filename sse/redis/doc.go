// Package sse provides Redis-backed building blocks for zerohttp SSE.
//
// Broadcaster wraps an in-memory sse.Hub with Redis Pub/Sub so events reach
// connections attached to other server instances. Local delivery stays on the
// hub path; messages published by the same instance are skipped when they come
// back through Redis. InstanceID must be unique among running instances. A
// connection must be registered before it subscribes; subscriptions for
// unregistered connections are ignored, duplicate Register calls and Register
// or Subscribe after Close are ignored, and an SSE connection is single-use.
// An instance
// subscribes to a topic's Redis channel only while it has local subscribers for
// that topic, and subscription changes are reconciled against the live
// refcount so concurrent changes cannot invert. Failed subscription commands
// are retried in the background with backoff while local subscribers remain.
// Publish operations are
// bounded by PublishTimeout, and events above MaxEventBytes are dropped before
// they are delivered locally or published. If the Pub/Sub channel closes
// unexpectedly, the error is reported through OnError and remote delivery
// stops; go-redis reconnects transient failures on its own. Close closes local
// connections, is safe to call from OnError or hub callbacks, and does not wait
// for the subscriber goroutine to exit.
//
// Replayer stores events in a Redis Stream so a reconnecting client can replay
// events after its Last-Event-ID. Pub/Sub is lossy, so store an event before
// broadcasting it when replay is required. Broadcaster.WithReplay subscribes
// before replaying, buffers live events during catch-up within configured
// global and per-connection limits, and skips IDs that were already replayed,
// including when they arrive through Pub/Sub after replay finishes. Redis
// stream IDs are deduplicated by high-water mark; other replay IDs use a
// bounded recent window whose size is set by MaxReplayDedupIDs. Replay ends at
// the newest stream entry present when it starts, so events appended during
// replay are delivered live instead of extending catch-up. An invalid
// Last-Event-ID replays from the beginning
// and is reported through OnError. ReplayerConfig.Topic tags stored
// events and filters Replay, so multiple topic-scoped replayers can share one
// stream; WithReplay rejects a topic-scoped replayer whose topic is not one of
// the live subscription topics. Stream operations are bounded by
// OperationTimeout, replay history is
// read in bounded pages, and oversized
// events are rejected at Store time and skipped during Replay. When
// WriteTimeout is positive, the ResponseWriter must support write deadlines;
// wrappers around the standard writer must implement Unwrap to expose them.
//
// Broadcaster and Replayer expose counters through Stats. Config.Metrics
// mirrors them into a zerohttp metrics registry; the Broadcaster also reports
// the current connection count (including connections catching up) and
// catch-up buffer bytes as gauges.
// Metrics series use the configured instance, stream, and topic values as
// labels, so keep those bounded. OnError callbacks are called from multiple
// goroutines and panics from them are recovered. The Redis client is owned by
// the caller, is not closed by either type, and its TLS and ACL configuration
// remains the caller's responsibility.
//
// The broadcaster keeps one PubSub connection. Redis Cluster replicates Pub/Sub
// across nodes, but multi-shard redis.Ring does not; use a single-shard Ring or
// Redis Cluster for multi-instance topic delivery.
//
// The public API follows semantic versioning from the first tagged release.
package sse
