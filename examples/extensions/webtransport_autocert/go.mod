module github.com/alexferl/zerohttp-contrib/examples/extensions/webtransport_autocert

go 1.27.0

require (
	github.com/alexferl/zerohttp v0.100.0
	github.com/alexferl/zerohttp-contrib/extensions/autocert v0.2.0
	github.com/alexferl/zerohttp-contrib/extensions/webtransport v0.3.0
	github.com/quic-go/quic-go v0.66.0
	github.com/quic-go/webtransport-go v0.14.0
	golang.org/x/crypto v0.60.0
)

require (
	github.com/dunglas/httpsfv v1.1.2 // indirect
	github.com/quic-go/qpack v0.6.0 // indirect
	golang.org/x/net v0.63.0 // indirect
	golang.org/x/sys v0.50.0 // indirect
	golang.org/x/text v0.44.0 // indirect
)

replace (
	github.com/alexferl/zerohttp-contrib/extensions/autocert => ../../../extensions/autocert
	github.com/alexferl/zerohttp-contrib/extensions/webtransport => ../../../extensions/webtransport
)
