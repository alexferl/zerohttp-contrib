---
title: Redis
weight: 1
---

The Redis module under `sse/redis` provides two building blocks:

- `Broadcaster`, an `sse.Broadcaster` backed by Redis Pub/Sub for
  cross-instance fan-out.
- `Replayer`, an `sse.Replayer` backed by Redis Streams so a reconnecting
  client can replay events after its `Last-Event-ID`.

Redis Pub/Sub is lossy, so use both together when clients may reconnect: store
the event before broadcasting it.

```shell
go get github.com/alexferl/zerohttp-contrib/sse/redis
go get github.com/redis/go-redis/v9
```

## Broadcaster

The package is named `sse`, so alias the import to distinguish it from the
core package.

```go
import (
    redissses "github.com/alexferl/zerohttp-contrib/sse/redis"
    "github.com/alexferl/zerohttp/sse"
    "github.com/redis/go-redis/v9"
)

client := redis.NewClient(&redis.Options{Addr: "localhost:6379"})
defer client.Close()

broadcaster := redissses.New(client, redissses.Config{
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

app.POST("/publish", zh.HandlerFunc(func(w http.ResponseWriter, r *http.Request) error {
    broadcaster.BroadcastTo(r.Context(), "news", sse.Event{
        Name: "news",
        Data: []byte(r.URL.Query().Get("msg")),
    })
    _, err := fmt.Fprintf(w, "sent to %d local subscribers\n", broadcaster.TopicCount("news"))
    return err
}))
```

`redissses.Config` fields:

| Field | Default | Description |
|---|---|---|
| `ChannelPrefix` | `sse:` | Prefix for Redis Pub/Sub channels. The global broadcast channel is the prefix with an empty topic; a topic `news` uses `<prefix>news`. |
| `InstanceID` | random | Identifies this process in published messages. Messages from the same instance are skipped to avoid duplicate local delivery. |
| `OnError` | nil | Called for asynchronous publish, decode, and subscription errors. It may be called from multiple goroutines. |

`Broadcaster` embeds `*sse.Hub`, so `OnBroadcast`, `OnBroadcastTo`, and
`WriteTimeout` are available for local delivery tuning. `Broadcast` delivers to
every local connection and publishes to the global channel. `BroadcastTo`
delivers to local topic subscribers and publishes to the topic's channel. An
instance subscribes to a topic's Redis channel only while it has local
subscribers for that topic.

`Close` stops the subscriber goroutine and closes the PubSub connection. It
does not close the Redis client.

## Replayer

```go
replayer := redissses.NewReplayer(client, redissses.ReplayerConfig{
    StreamKey: "myapp:sse:news",
    MaxLen:    1000,
})

app.GET("/events", zh.HandlerFunc(func(w http.ResponseWriter, r *http.Request) error {
    // Replays events after Last-Event-ID before returning the connection.
    stream, err := sse.WithReplay(w, r, replayer)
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

app.POST("/publish", zh.HandlerFunc(func(w http.ResponseWriter, r *http.Request) error {
    event := replayer.Store(sse.Event{
        Name: "news",
        Data: []byte(r.URL.Query().Get("msg")),
    })
    broadcaster.BroadcastTo(r.Context(), "news", event)
    return nil
}))
```

`redissses.ReplayerConfig` fields:

| Field | Default | Description |
|---|---|---|
| `StreamKey` | `sse:events` | Redis Stream that holds events. |
| `MaxLen` | `1000` | Approximate stream length cap. Zero uses the default. |
| `OnError` | nil | Called when `Store` cannot persist an event. `Replay` returns its errors directly. |

`Store` writes with `XADD` and returns the event with the Redis Stream ID as
`sse.Event.ID`. `Replay` reads with `XRANGE` and sends events in stream order.
`Store` cannot return an error because the core `sse.Replayer` interface does
not allow one; persistence failures are reported through `OnError`, and the
event is returned unchanged.

The replayer does not record a topic in the stream. Use a separate
`StreamKey` per topic when replaying topic-scoped connections, or store only
events for one logical stream.

## Reference

- [Example](https://github.com/alexferl/zerohttp-contrib/tree/master/examples/sse/redis)
- [API reference](https://pkg.go.dev/github.com/alexferl/zerohttp-contrib/sse/redis)
- [zerohttp SSE package](https://alexferl.github.io/zerohttp/docs/packages/sse/)
