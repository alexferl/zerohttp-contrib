module github.com/alexferl/zerohttp-contrib/examples/adapters/zerolog

go 1.27.0

require (
	github.com/alexferl/zerohttp v0.100.0
	github.com/alexferl/zerohttp-contrib/adapters/zerolog v0.2.0
	github.com/rs/zerolog v1.35.1
)

require (
	github.com/mattn/go-colorable v0.1.14 // indirect
	github.com/mattn/go-isatty v0.0.21 // indirect
	golang.org/x/sys v0.43.0 // indirect
)

replace github.com/alexferl/zerohttp-contrib/adapters/zerolog => ../../../adapters/zerolog
