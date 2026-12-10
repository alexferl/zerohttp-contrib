package main

import (
	"fmt"
	"log"
	"net/http"
	"os"
	"time"

	zh "github.com/alexferl/zerohttp"
	redissses "github.com/alexferl/zerohttp-contrib/sse/redis"
	"github.com/alexferl/zerohttp/sse"
	"github.com/redis/go-redis/v9"
)

func main() {
	addr := os.Getenv("ADDR")
	if addr == "" {
		addr = ":8080"
	}

	client := redis.NewClient(&redis.Options{Addr: "localhost:6379"})
	defer func() { _ = client.Close() }()

	broadcaster := redissses.New(client, redissses.Config{
		ChannelPrefix: "example:sse:",
	})
	defer func() { _ = broadcaster.Close() }()

	replayer := redissses.NewReplayer(client, redissses.ReplayerConfig{
		StreamKey: "example:sse:news",
	})

	// WriteTimeout must stay zero for long-lived SSE connections.
	server := &http.Server{
		Addr:         addr,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 0,
		IdleTimeout:  120 * time.Second,
	}

	app := zh.New(zh.Config{Server: server})

	app.GET("/events/all", zh.HandlerFunc(func(w http.ResponseWriter, r *http.Request) error {
		stream, err := sse.New(w, r)
		if err != nil {
			return err
		}
		defer func() { _ = stream.Close() }()

		broadcaster.Register(r.Context(), stream)
		defer broadcaster.Unregister(r.Context(), stream)

		_ = stream.Send(sse.Event{Name: "info", Data: []byte("connected to broadcast")})
		<-r.Context().Done()
		return nil
	}))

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

		_ = stream.Send(sse.Event{Name: "info", Data: []byte("subscribed to news")})
		<-r.Context().Done()
		return nil
	}))

	app.POST("/publish", zh.HandlerFunc(func(w http.ResponseWriter, r *http.Request) error {
		msg := r.URL.Query().Get("msg")
		if msg == "" {
			msg = "hello on " + addr
		}

		event := replayer.Store(sse.Event{
			Name: "news",
			Data: []byte(msg),
		})
		broadcaster.BroadcastTo(r.Context(), "news", event)

		_, err := fmt.Fprintf(w, "sent to %d local subscribers\n", broadcaster.TopicCount("news"))
		return err
	}))

	app.POST("/broadcast", zh.HandlerFunc(func(w http.ResponseWriter, r *http.Request) error {
		msg := r.URL.Query().Get("msg")
		if msg == "" {
			msg = "broadcast from " + addr
		}

		broadcaster.Broadcast(r.Context(), sse.Event{
			Name: "broadcast",
			Data: []byte(msg),
		})

		_, err := fmt.Fprintf(w, "sent to %d local connections\n", broadcaster.ConnectionCount())
		return err
	}))

	log.Fatal(app.Start())
}
