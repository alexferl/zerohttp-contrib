---
title: Redis
weight: 1
---

`sse/redis` provides two building blocks:

- `Broadcaster`: Redis Pub/Sub fan-out across instances, implementing
  `sse.Broadcaster`.
- `Replayer`: Redis Streams replay after `Last-Event-ID`, implementing
  `sse.Replayer`.

Pub/Sub is lossy, so store an event before broadcasting it when replay is
needed.

```shell
go get github.com/alexferl/zerohttp-contrib/sse/redis
go get github.com/redis/go-redis/v9
```

## Broadcaster

The package is named `sse`, so alias the import.

```go
import (
    redissse "github.com/alexferl/zerohttp-contrib/sse/redis"
    "github.com/alexferl/zerohttp/sse"
    "github.com/redis/go-redis/v9"
)

client := redis.NewClient(&redis.Options{Addr: "localhost:6379"})
defer client.Close()

broadcaster := redissse.New(client, redissse.Config{
    ChannelPrefix: "myapp:sse:",
})
defer broadcaster.Close()

app.GET("/events", zh.HandlerFunc(func(w http.ResponseWriter, r *http.Request) error {
    stream, err := sse.New(w, r)
    if err != nil {
        return err
    }
    defer func() { _ = stream.Close() }()

    broadcaster.Register(r.Context(), stream)
    defer broadcaster.Unregister(r.Context(), stream)

    broadcaster.Subscribe(r.Context(), stream, "news")
    defer broadcaster.Unsubscribe(r.Context(), stream, "news")

    <-r.Context().Done()
    return nil
}))
```

| Field | Default | Description |
|---|---|---|
| `ChannelPrefix` | `sse:` | Pub/Sub channel prefix. Topic `news` uses `<prefix>news`; the global channel is the prefix alone. |
| `InstanceID` | random | Skips this instance's own messages to avoid duplicate local delivery. Must be unique among running instances; a stable per-instance value such as a pod name keeps metric labels consistent. |
| `OnError` | nil | Async publish, decode, subscription, size, and channel-close errors, plus invalid `Last-Event-ID` values. Panics from the callback are recovered. |
| `PublishTimeout` | `5s` | Bounds each publish. Negative disables. |
| `MaxEventBytes` | `1 MiB` | Maximum encoded wire message. Oversized events are dropped everywhere. Negative disables. |
| `MaxReplayBufferBytes` | `8 MiB` | Caps events buffered across all `WithReplay` catch-ups. Exceeding it fails that replay. Negative disables. |
| `MaxReplayBufferBytesPerConnection` | `2 MiB` | Per-connection catch-up cap, so one client cannot consume the global budget. Negative disables. |
| `MaxReplayDedupIDs` | `1024` | Bounds non-ordered replay IDs kept for duplicate suppression. Redis Stream IDs use a high-water mark and are unaffected. Negative retains every ID, using memory proportional to replay size. |
| `WriteTimeout` | `10s` | Bounds local and catch-up writes. Negative disables. |
| `OnBroadcast` / `OnBroadcastTo` | nil | Hooks for local global/topic delivery. They are not called for replayed or catch-up events. |
| `Metrics` | nil | Optional zerohttp registry, e.g. `app.Metrics()`. Mirrors `Stats()` counters and the connection/buffer gauges; broadcaster series are labeled by `instance`. |

`Client` accepts `*redis.Client`, `*redis.ClusterClient`, and
`redis.UniversalClient`. Redis Cluster replicates Pub/Sub, but multi-shard
`*redis.Ring` does not; use a single-shard Ring or Redis Cluster for topic
fan-out.

`Broadcast` reaches every local connection and the global channel.
`BroadcastTo` reaches local topic subscribers and the topic channel;
`BroadcastTo(ctx, "", event)` is global. An instance subscribes to a topic's
Redis channel only while it has local subscribers. A failed SUBSCRIBE or
UNSUBSCRIBE is retried in the background with backoff until it succeeds or the
broadcaster closes.

Call `Register` before `Subscribe`. Subscribing an unregistered connection,
one the hub removed after a failed write, or one after `Close` is ignored. An
`*sse.SSE` is single-use. `Register` is also ignored after `Close` and for a
connection that is already registered or catching up.
`Broadcaster` releases per-connection topic subscriptions when the local hub
drops a failed connection.

Encoding happens once before local delivery, so `MaxEventBytes` applies to
local and remote delivery consistently. `Close` closes the PubSub and local SSE
connections, does not close the Redis client, and is safe to call from `OnError`
or hub callbacks. Broadcasts after `Close` are ignored.

go-redis reconnects transient failures and resubscribes. If the Pub/Sub channel
closes permanently, `OnError` fires, `Stats().ChannelCloses` increments, and
remote delivery stops; recreate the broadcaster. See `Stats()` for published,
received, error, dropped, replay-overflow, and channel-close counters. Pass
`app.Metrics()` as `Config.Metrics` to mirror them into zerohttp metrics;
`metrics.Config.Registry` does the same when supplying the registry before app
construction. The registry also receives `sse_redis_broadcaster_connections`
and `sse_redis_broadcaster_replay_buffer_bytes` gauges. Labels are the
configured `instance`, `stream`, and `topic` values, so keep them bounded.

## Replayer

```go
replayer := redissse.NewReplayer(client, redissse.ReplayerConfig{
    StreamKey: "myapp:sse:events",
    Topic:     "news",
})

// Registers, subscribes, and replays after Last-Event-ID while holding live
// delivery so no event is missed between replay and subscription. Pass more
// than one topic to subscribe to several.
stream, err := broadcaster.WithReplay(w, r, replayer, "news")
defer broadcaster.Unregister(r.Context(), stream)
defer broadcaster.Unsubscribe(r.Context(), stream, "news")
```

Use `Broadcaster.WithReplay` instead of core `sse.WithReplay` followed by
`Register`/`Subscribe`: it subscribes before replay, buffers live events during
catch-up, skips IDs already replayed, then resumes delivery in order. A stale or
non-stream `Last-Event-ID` replays retained history from the beginning and is
reported through the replayer's `OnError`. Replay writes are bounded by
`WriteTimeout`, and catch-up memory by the global and per-connection buffer
limits. A positive `WriteTimeout` requires a ResponseWriter that supports write
deadlines (the standard `net/http` writer does); wrappers around it must
implement `Unwrap() http.ResponseWriter`. Set it negative to allow writers
without deadline support.

| Field | Default | Description |
|---|---|---|
| `StreamKey` | `sse:events` | Redis Stream holding events. |
| `Topic` | empty | Tags stored events and scopes replay. Empty reads every stream entry. |
| `MaxLen` | `1000` | Approximate stream cap. Negative disables trimming. |
| `OnError` | nil | Store failures, size drops, malformed replay entries, and invalid `Last-Event-ID` values. |
| `OperationTimeout` | `5s` | Bounds each `XADD` and `XRANGE`. Negative disables. |
| `MaxEventBytes` | `1 MiB` | Maximum event size for `Store`; oversized stored entries are skipped during replay. Negative disables. |
| `Metrics` | nil | Optional zerohttp registry, e.g. `app.Metrics()`. Mirrors `Stats()`; series are labeled by `stream` and `topic`. |

`Store` writes with `XADD`, tags the entry with `Topic`, and returns the event
with the Redis Stream ID as `sse.Event.ID`. Broadcast the returned event so its
ID participates in duplicate suppression. `Replay` reads with paged `XRANGE`
calls from `Last-Event-ID` to the newest entry, in order, skipping other topics,
so a reconnect does not load the whole retained stream at once. An invalid
`Last-Event-ID` replays from the beginning and is reported through `OnError`.
`MaxLen` therefore bounds replay size; disabling trimming removes that bound.

`Store` cannot return an error through `sse.Replayer`; failures and size drops
are reported through `OnError` and the event is returned unchanged. The
broadcaster limit includes the wire envelope, while the replayer limit measures
the event JSON alone.

### Sharing a stream across topics

Configure one replayer per topic against the same `StreamKey`:

```go
news := redissse.NewReplayer(client, redissse.ReplayerConfig{
    StreamKey: "myapp:sse:events",
    Topic:     "news",
})
sports := redissse.NewReplayer(client, redissse.ReplayerConfig{
    StreamKey: "myapp:sse:events",
    Topic:     "sports",
})
```

Each replayer stores and replays only its topic. An empty `Topic` reads every
entry, so use separate `StreamKey`s for independent unscoped streams.

`Replayer.Stats()` reports stored, replayed, error, decode, and dropped
counters. Pass `Config.Metrics` to mirror them into zerohttp metrics; replayer
series are labeled by `stream` and `topic`.

## Compatibility

The module follows semantic versioning from its first tagged release. Public
types, constructors, interfaces, and config fields are stable within a major
version; new configuration fields are added without breaking existing callers.
Metric names may gain new series but existing names and label keys are kept.

## Connection security

The Redis client belongs to the caller. Configure TLS with
`redis.Options.TLSConfig` (or the cluster/ring equivalent), ACL credentials with
`Username` and `Password`, and network isolation outside the library. The
broadcaster and replayer never inspect, log, or store credentials.

## Reference

- [Example](https://github.com/alexferl/zerohttp-contrib/tree/master/examples/sse/redis)
- [Full example application](https://github.com/alexferl/zerohttp-example-jobs): live job logs, replay, and cross-replica fan-out
- [API reference](https://pkg.go.dev/github.com/alexferl/zerohttp-contrib/sse/redis)
- [zerohttp SSE package](https://alexferl.github.io/zerohttp/docs/packages/sse/)
