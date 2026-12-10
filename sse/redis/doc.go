// Package sse provides a Redis-backed broadcaster for zerohttp SSE.
//
// Broadcaster wraps an in-memory sse.Hub with Redis Pub/Sub so events reach
// connections attached to other server instances. Local delivery stays on the
// hub path; messages published by the same instance are skipped when they come
// back through Redis.
//
// Broadcast sends to every connection. BroadcastTo sends to local and remote
// subscribers of a topic. An instance subscribes to a topic's Redis channel
// only while it has local subscribers for that topic.
//
// The Redis client is owned by the caller and is not closed by Close.
package sse
