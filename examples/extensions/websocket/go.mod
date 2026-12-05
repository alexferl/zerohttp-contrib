module github.com/alexferl/zerohttp-contrib/examples/extensions/websocket

go 1.27.0

require (
	github.com/alexferl/zerohttp v0.100.0
	github.com/alexferl/zerohttp-contrib/extensions/websocket v0.2.0
	github.com/gorilla/websocket v1.5.3
)

replace github.com/alexferl/zerohttp-contrib/extensions/websocket => ../../../extensions/websocket
