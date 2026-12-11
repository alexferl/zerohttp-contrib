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

	addr, err := loader.GetValue[string]("server.addr")
	if err != nil {
		log.Fatal(err)
	}
	readTimeout, err := loader.GetValue[time.Duration]("server.read_timeout")
	if err != nil {
		log.Fatal(err)
	}
	tags, err := loader.GetSlice[string]("service.tags")
	if err != nil {
		log.Fatal(err)
	}
	labels, err := loader.GetStringMap[string]("service.labels")
	if err != nil {
		log.Fatal(err)
	}

	fmt.Printf("config file:  %s\n", loader.ConfigPath())
	fmt.Printf("addr:         %s\n", addr)
	fmt.Printf("read timeout: %s\n", readTimeout)
	fmt.Printf("tags:         %v\n", tags)
	fmt.Printf("labels:       %v\n", labels)
}
