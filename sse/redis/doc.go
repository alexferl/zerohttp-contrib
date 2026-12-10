// Package sse provides Redis-backed building blocks for zerohttp SSE.
//
// Broadcaster wraps an in-memory sse.Hub with Redis Pub/Sub so events reach
// connections attached to other server instances. Local delivery stays on the
// hub path; messages published by the same instance are skipped when they come
// back through Redis. An instance subscribes to a topic's Redis channel only
// while it has local subscribers for that topic.
//
// Replayer stores events in a Redis Stream so a reconnecting client can replay
// events after its Last-Event-ID. Pub/Sub is lossy, so store an event before
// broadcasting it when replay is required.
//
// The Redis client is owned by the caller and is not closed by Broadcaster or
// Replayer.
package sse
