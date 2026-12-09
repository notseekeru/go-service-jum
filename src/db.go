package main

import (
	"context"
	"os"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)


var pool *pgxpool.Pool
var err error
var cancel context.CancelFunc

func db() {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	dbUrl := os.Getenv("DATABASE_URL")
	fmt.Println("Connecting to the database with URL:", dbUrl)
	pool, err = pgxpool.New(ctx, dbUrl)
	if err != nil {
		panic(err)
	}

	fmt.Println("Connected to the database successfully!")

	if err = pool.Ping(ctx); err != nil {
		panic(fmt.Errorf("unable to ping database: %w", err))
	}

	fmt.Println("Pinged the database successfully!")
}
