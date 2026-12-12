// Package websocket provides WebSocket support for zerohttp.
//
// This adapter integrates gorilla/websocket with zerohttp, enabling
// WebSocket connections for real-time bidirectional communication.
//
// Features:
//   - WebSocket upgrade handling
//   - Bidirectional message support
//   - Concurrent connection handling
//   - Configurable read/write buffer sizes
//   - Context-aware reads and writes with deadline and cancellation support
//   - Portable close errors (websocket.CloseError)
//
// Installation:
//
//	go get go.zerohttp.dev/contrib/extensions/websocket/v2
//
// See https://github.com/gorilla/websocket for more information.
package websocket
