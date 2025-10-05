package db

import (
	"context"
	"os"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

func NewPool(ctx context.Context, dsn string, maxConns, maxIdle int, life time.Duration) (*pgxpool.Pool, error) {
	cfg, err := pgxpool.ParseConfig(dsn)
	if err != nil {
		return nil, err
	}

	// Set search_path ke schema (ambil dari env DB_SCHEMA)
	if schema := os.Getenv("DB_SCHEMA"); schema != "" {
		if cfg.ConnConfig.RuntimeParams == nil {
			cfg.ConnConfig.RuntimeParams = map[string]string{}
		}
		cfg.ConnConfig.RuntimeParams["search_path"] = schema + ",public"
	}

	cfg.MaxConns = int32(maxConns)
	cfg.MaxConnIdleTime = life

	return pgxpool.NewWithConfig(ctx, cfg)
}
