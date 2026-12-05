module github.com/alexferl/zerohttp-contrib/examples/adapters/huma

go 1.27.0

require (
	github.com/alexferl/zerohttp v0.102.0
	github.com/alexferl/zerohttp-contrib/adapters/huma v0.3.0
	github.com/danielgtaylor/huma/v2 v2.41.0
)

replace github.com/alexferl/zerohttp-contrib/adapters/huma => ../../../adapters/huma
