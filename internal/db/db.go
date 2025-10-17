package db

import (
	"context"
	"fmt"
	"project-2/internal/config"

	"github.com/jackc/pgx/v5/pgxpool"
)

func Init(ctx *context.Context, cfg *config.Config) (*pgxpool.Pool, error) {
	connectionString := buildConnectionString(cfg)
	dbConfig, err := pgxpool.ParseConfig(connectionString)

	if err != nil {
		return nil, err
	}

	dbConfig.MaxConns = 10
	pool, err := pgxpool.NewWithConfig(*ctx, dbConfig)

	if err != nil {
		return nil, err
	}

	if err = pool.Ping(*ctx); err != nil {
		return nil, err
	}

	fmt.Println("Database 🥳 connection pool initialized successfully ✅")
	return pool, nil
}

func buildConnectionString(cfg *config.Config) string {
	s := fmt.Sprintf(
		"user=%s password=%s host=%s port=%s dbname=%s sslmode=disable",
		cfg.DB_USER, cfg.DB_PASSWORD,
		cfg.DB_HOST, cfg.DB_PORT, cfg.DB_NAME,
	)

	return s
}
