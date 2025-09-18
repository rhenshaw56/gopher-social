package db

import (
	"context"
	"database/sql"
	"time"

	_ "github.com/lib/pq"
)

//type dbConfig struct {
//	addr string
//	maxOpenConn int
//	maxIdleConn int
//	maxLifetime string
//}

func New(addr string, maxOpenConn int, maxIdleConn int, maxLifetime string) (*sql.DB, error) {
	db, err := sql.Open("postgres", addr)
	if err != nil {
		return nil, err
	}

	duration, err := time.ParseDuration(maxLifetime)
	if err != nil {
		return nil, err
	}

	db.SetMaxOpenConns(maxOpenConn)
	db.SetMaxIdleConns(maxIdleConn)
	db.SetConnMaxLifetime(duration)

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()


	if err := db.PingContext(ctx); err != nil {
		return nil, err
	}
	return db, nil
}
