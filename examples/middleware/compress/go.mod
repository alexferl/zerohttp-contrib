module github.com/alexferl/zerohttp-contrib/examples/middleware/compress

go 1.27.0

require (
	github.com/alexferl/zerohttp v1.7.0
	github.com/alexferl/zerohttp-contrib/middleware/compress/brotli v0.1.0
	github.com/alexferl/zerohttp-contrib/middleware/compress/zstd v0.1.0
)

require (
	github.com/andybalholm/brotli v1.3.0 // indirect
	github.com/klauspost/compress v1.20.5 // indirect
)

replace github.com/alexferl/zerohttp-contrib/middleware/compress/brotli => ../../../middleware/compress/brotli

replace github.com/alexferl/zerohttp-contrib/middleware/compress/zstd => ../../../middleware/compress/zstd
