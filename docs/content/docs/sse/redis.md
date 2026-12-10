---
title: Redis
weight: 1
---

The Redis module under `sse/redis` implements `sse.Broadcaster` with Redis
Pub/Sub. Local connections are served by an embedded `sse.Hub`; published
events reach connections on other instances.

```shell
go get github.com/alexferl/zerohttp-contrib/sse/redis
go get github.com/redis/go-redis/v9
```

## Usage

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

`Config` fields:

| Field | Default | Description |
|---|---|---|
| `ChannelPrefix` | `sse:` | Prefix for Redis Pub/Sub channels. The global broadcast channel is the prefix with an empty topic; a topic `news` uses `<prefix>news`. |
| `InstanceID` | random | Identifies this process in published messages. Messages from the same instance are skipped to avoid duplicate local delivery. |
| `OnError` | nil | Called for asynchronous publish, decode, and subscription errors. It may be called from multiple goroutines. |

## Behavior

- `Broadcast` delivers to every local connection and publishes to the global
  channel.
- `BroadcastTo` delivers to local topic subscribers and publishes to the
  topic's channel.
- An instance subscribes to a topic's Redis channel only while it has local
  subscribers for that topic. The subscription is released when the last local
  subscriber unsubscribes or unregisters.
- `Close` stops the subscriber goroutine and closes the PubSub connection. It
  does not close the Redis client.

`Broadcaster` embeds `*sse.Hub`, so `OnBroadcast`, `OnBroadcastTo`, and
`WriteTimeout` are available for local delivery tuning.

## Reference

- [Example](https://github.com/alexferl/zerohttp-contrib/tree/master/examples/sse/redis)
- [API reference](https://pkg.go.dev/github.com/alexferl/zerohttp-contrib/sse/redis)
- [zerohttp SSE package](https://alexferl.github.io/zerohttp/docs/packages/sse/)
