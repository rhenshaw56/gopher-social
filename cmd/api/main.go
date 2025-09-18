package main

import (
	"log"

	"github.com/rhenshaw56/social/internal/db"
	"github.com/rhenshaw56/social/internal/env"
	"github.com/rhenshaw56/social/internal/store"
)

func main() {
	cfg := config{
		addr: env.GetString("API_ADDR", ":8080"),
		db: dbConfig{
			addr: env.GetString("DB_ADDR", "postgres://user:adminpassword@localhost/social?sslmode=disable"),
			maxOpenConn: env.GetInt("DB_MAX_OPEN_CONN", 30),
			maxIdleConn: env.GetInt("DB_MAX_IDLE_CONN", 30),
			maxLifetime: env.GetString("DB_MAX_LIFETIME", "10m"),
		},
	}

	db, err := db.New(cfg.db.addr, cfg.db.maxOpenConn, cfg.db.maxIdleConn, cfg.db.maxLifetime)
	if err != nil {
		log.Panic(err)
	}

	defer db.Close()
	log.Println("Database connection established")

	store := store.NewPostgresStorage(db)

	app := &application{
		config: cfg,
		store:  store,
	}


	log.Fatal(app.run(app.mount()))
}
