module github.com/alexferl/zerohttp-contrib/examples/middleware/idempotency

go 1.27.0

require (
	github.com/alexferl/zerohttp v1.9.2-0.20261210205359-7cf488d061ad
	github.com/alexferl/zerohttp-contrib/middleware/idempotency/redis v0.1.0
	github.com/redis/go-redis/v9 v9.24.1
)

require (
	github.com/cespare/xxhash/v2 v2.3.0 // indirect
	go.uber.org/atomic v1.12.0 // indirect
	golang.org/x/sys v0.50.0 // indirect
)

replace github.com/alexferl/zerohttp-contrib/middleware/idempotency/redis => ../../../middleware/idempotency/redis
