package main

import (
	"log"

	"github.com/rhenshaw56/social/internal/env"
)

func main() {
	cfg := config{
		addr: env.GetString("API_ADDR", ":8080"),
	}
	app := &application{
		config: cfg,
	}

	log.Fatal(app.run(app.mount()))
}
