module github.com/alexferl/zerohttp-contrib/examples/extensions/autocert

go 1.27.0

require (
	github.com/alexferl/zerohttp v1.4.1
	github.com/alexferl/zerohttp-contrib/extensions/autocert v1.0.1
	golang.org/x/crypto v0.60.0
)

require (
	golang.org/x/net v0.63.0 // indirect
	golang.org/x/text v0.44.0 // indirect
)

replace github.com/alexferl/zerohttp-contrib/extensions/autocert => ../../../extensions/autocert
