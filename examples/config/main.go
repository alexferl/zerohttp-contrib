package main

import (
	"errors"
	"fmt"
	"log"
	"time"

	"github.com/alexferl/zerohttp-contrib/config"
)

func main() {
	loader := config.New("configexample")
	loader.Value("addr", "server.addr", ":8080", "HTTP listen address")
	loader.Value("read-timeout", "server.read_timeout", 5*time.Second, "request read timeout")
	loader.Slice("tags", "service.tags", []string{"api"}, "service tags")
	loader.StringMap("labels", "service.labels", map[string]string{"env": "dev"}, "service labels")

	if err := loader.Load(); err != nil {
		if errors.Is(err, config.ErrHelp) {
			return
		}
		log.Fatal(err)
	}

	fmt.Printf("config file:  %s\n", loader.ConfigPath())
	fmt.Printf("addr:         %s\n", loader.GetValue[string]("server.addr"))
	fmt.Printf("read timeout: %s\n", loader.GetValue[time.Duration]("server.read_timeout"))
	fmt.Printf("tags:         %v\n", loader.GetSlice[string]("service.tags"))
	fmt.Printf("labels:       %v\n", loader.GetStringMap[string]("service.labels"))
}
