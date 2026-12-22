package db

import (
	"context"
	"log"

	"github.com/biswasakashdev/foodcloud/internal/config"
	"github.com/jackc/pgx/v5/pgxpool"
)

func NewConnectionPool(ctx context.Context, cnfg *config.AppConfig) *pgxpool.Pool {
	pool, err := pgxpool.New(ctx, cnfg.DatabaseURL)
	if err != nil {
		log.Fatalf("Unable to connect to database: %v\n", err)
	}

	// Verify the connection
	if err := pool.Ping(ctx); err != nil {
		log.Fatalf("Database ping failed: %v\n", err)
	}

	return pool
}
