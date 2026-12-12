package websocket

import (
	"context"
	"errors"
	"net"
	"net/http"
	"time"

	"github.com/gorilla/websocket"
	zwebsocket "go.zerohttp.dev/zerohttp/v2/extensions/websocket"
)

// closeTimeout bounds the best-effort close frame sent by Conn.Close.
const closeTimeout = time.Second

// Upgrader wraps gorilla/websocket to implement websocket.Upgrader
type Upgrader struct {
	upgrader *websocket.Upgrader
}

// NewUpgrader creates a new WebSocket upgrader adapter.
// If upgrader is nil, a default gorilla/websocket.Upgrader is used.
func NewUpgrader(upgrader *websocket.Upgrader) *Upgrader {
	if upgrader == nil {
		upgrader = &websocket.Upgrader{}
	}
	return &Upgrader{upgrader: upgrader}
}

func (m *Upgrader) Upgrade(w http.ResponseWriter, r *http.Request) (zwebsocket.Connection, error) {
	conn, err := m.upgrader.Upgrade(w, r, nil)
	if err != nil {
		return nil, err
	}
	return &Conn{conn: conn}, nil
}

// Conn wraps gorilla/websocket.Conn to implement websocket.Connection
type Conn struct {
	conn *websocket.Conn
}

// ReadMessage reads the next message, honoring ctx's deadline and
// cancellation. Canceling ctx interrupts a blocked read and the returned
// error is ctx.Err(). A close frame sent by the peer is returned as a
// websocket.CloseError.
func (c *Conn) ReadMessage(ctx context.Context) (zwebsocket.MessageType, []byte, error) {
	if err := ctx.Err(); err != nil {
		return 0, nil, err
	}
	if err := c.conn.SetReadDeadline(deadlineFor(ctx)); err != nil {
		return 0, nil, err
	}
	stop := context.AfterFunc(ctx, func() {
		// Expiring the read deadline interrupts ReadMessage. The next call
		// resets it.
		_ = c.conn.SetReadDeadline(time.Now())
	})
	defer stop()

	messageType, data, err := c.conn.ReadMessage()
	if err != nil {
		return 0, nil, contextOrCloseError(ctx, err)
	}
	return zwebsocket.MessageType(messageType), data, nil
}

// WriteMessage writes a message, honoring ctx's deadline and cancellation.
// Canceling ctx interrupts a blocked write and the returned error is ctx.Err().
func (c *Conn) WriteMessage(ctx context.Context, messageType zwebsocket.MessageType, data []byte) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if err := c.conn.SetWriteDeadline(deadlineFor(ctx)); err != nil {
		return err
	}
	stop := context.AfterFunc(ctx, func() {
		// Expiring the write deadline interrupts WriteMessage. The next call
		// resets it.
		_ = c.conn.SetWriteDeadline(time.Now())
	})
	defer stop()

	if err := c.conn.WriteMessage(int(messageType), data); err != nil {
		return contextOrCloseError(ctx, err)
	}
	return nil
}

// Close sends a best-effort normal-closure frame, then closes the connection.
// WriteControl may safely run concurrently with other writes.
func (c *Conn) Close() error {
	_ = c.conn.WriteControl(
		websocket.CloseMessage,
		websocket.FormatCloseMessage(websocket.CloseNormalClosure, ""),
		time.Now().Add(closeTimeout),
	)
	return c.conn.Close()
}

func (c *Conn) RemoteAddr() net.Addr {
	return c.conn.RemoteAddr()
}

// deadlineFor returns ctx's deadline, or the zero time so a previous call's
// deadline does not leak into this one.
func deadlineFor(ctx context.Context) time.Time {
	if deadline, ok := ctx.Deadline(); ok {
		return deadline
	}
	return time.Time{}
}

// contextOrCloseError reports context cancellation when it caused the
// operation to fail, and otherwise translates gorilla's close error into the
// portable zerohttp type. The connection deadline is derived from ctx, so an
// expired deadline that surfaces as an I/O timeout is reported as
// context.DeadlineExceeded; the transport can time out just before the
// context's own timer records the deadline.
func contextOrCloseError(ctx context.Context, err error) error {
	if ctxErr := ctx.Err(); ctxErr != nil {
		return ctxErr
	}
	if deadline, ok := ctx.Deadline(); ok && !time.Now().Before(deadline) && isTimeout(err) {
		return context.DeadlineExceeded
	}
	return translateCloseError(err)
}

func isTimeout(err error) bool {
	var netErr net.Error
	return errors.As(err, &netErr) && netErr.Timeout()
}

func translateCloseError(err error) error {
	if closeErr, ok := errors.AsType[*websocket.CloseError](err); ok {
		return &zwebsocket.CloseError{
			Code:   zwebsocket.CloseCode(closeErr.Code),
			Reason: closeErr.Text,
		}
	}
	return err
}
