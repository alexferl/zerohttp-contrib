---
title: WebSocket
weight: 3
---

The WebSocket extension wraps `gorilla/websocket` and implements zerohttp's
minimal upgrader and connection interfaces.

```shell
go get github.com/alexferl/zerohttp-contrib/extensions/websocket
go get github.com/gorilla/websocket
```

## Usage

```go
import (
    zh "github.com/alexferl/zerohttp"
    zcws "github.com/alexferl/zerohttp-contrib/extensions/websocket"
    "github.com/gorilla/websocket"
)

upgrader := zcws.NewUpgrader(&websocket.Upgrader{
    CheckOrigin: func(r *http.Request) bool {
        return true
    },
})

app := zh.New(zh.Config{
    Extensions: zh.ExtensionsConfig{
        WebSocketUpgrader: upgrader,
    },
})

app.GET("/ws", zh.HandlerFunc(func(w http.ResponseWriter, r *http.Request) error {
    conn, err := app.WebSocketUpgrader().Upgrade(w, r)
    if err != nil {
        return err
    }
    defer conn.Close()

    for {
        messageType, msg, err := conn.ReadMessage()
        if err != nil {
            return nil
        }
        if err := conn.WriteMessage(messageType, msg); err != nil {
            return nil
        }
    }
}))
```

`NewUpgrader(nil)` uses gorilla's default upgrader. The returned `Conn` exposes
`ReadMessage`, `WriteMessage`, `Close`, and `RemoteAddr`.

Exclude WebSocket routes from middleware that assumes short-lived requests,
such as timeouts and bulkheads.

## Reference

- [Example](https://github.com/alexferl/zerohttp-contrib/tree/master/examples/extensions/websocket)
- [API reference](https://pkg.go.dev/github.com/alexferl/zerohttp-contrib/extensions/websocket)
- [zerohttp WebSocket interface](https://alexferl.github.io/zerohttp/docs/packages/extensions/websocket/)
