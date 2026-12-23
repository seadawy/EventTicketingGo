package database

import (
	"context"
	"fmt"
	"os"

	"github.com/jackc/pgx/v5/pgxpool"
)

func PostgresConnect() (*pgxpool.Pool, error) {
	ctx := context.Background()

	dbpool, err := pgxpool.New(
		ctx,
		os.Getenv("POSTGRES_DATABASE_URL"),
	)

	if err != nil {
		return nil, fmt.Errorf("create database pool: %w", err)
	}

	if err := dbpool.Ping(ctx); err != nil {
		dbpool.Close()
		return nil, fmt.Errorf("connect to database: %w", err)
	}

	return dbpool, nil
}
