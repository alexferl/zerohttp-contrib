package main

import (
	"log"
	"net/http"

	zh "github.com/alexferl/zerohttp"
	redisidempotency "github.com/alexferl/zerohttp-contrib/middleware/idempotency/redis"
	zidempotency "github.com/alexferl/zerohttp/middleware/idempotency"
	"github.com/redis/go-redis/v9"
)

func main() {
	// Create Redis client
	client := redis.NewClient(&redis.Options{
		Addr: "localhost:6379",
	})

	// Create Redis-backed idempotency store
	store := redisidempotency.New(client, redisidempotency.Config{
		KeyPrefix: "idempotency",
	})

	app := zh.New()

	// Use idempotency middleware with Redis store
	app.Use(zidempotency.New(zidempotency.Config{
		Store: store,
	}))

	app.POST("/payments", zh.HandlerFunc(func(w http.ResponseWriter, r *http.Request) error {
		// Process payment...
		log.Println("Processing payment...")
		return zh.R.JSON(w, http.StatusCreated, zh.M{
			"status":  "success",
			"message": "Payment processed",
		})
	}))

	log.Fatal(app.Start())
}
