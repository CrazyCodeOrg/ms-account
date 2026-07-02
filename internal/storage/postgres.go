package storage

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/jackc/pgx/v5/stdlib"
	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/pressly/goose/v3"
)

type PostgresConfig struct {
	Database      string `env:"POSTGRES_DATABASE"`
	Password      string `env:"POSTGRES_PASSWORD"`
	Host          string `env:"POSTGRES_HOST"`
	Port          string `env:"POSTGRES_PORT"`
	Username      string `env:"POSTGRES_USER"`
	MigrationsDir string `env:"POSTGRES_MIGRATIONS_DIR"`
	SSLMode       string `env:"POSTGRES_SSLMODE"`
}

func NewPostgresDb(ctx context.Context, config PostgresConfig) (*pgxpool.Pool, error) {
	dsnString := fmt.Sprintf(
		"postgres://%s:%s@%s:%s/%s?sslmode=%s",
		config.Username,
		config.Password,
		config.Host,
		config.Port,
		config.Database,
		config.SSLMode,
	)

	poolConfig, err := pgxpool.ParseConfig(dsnString)
	if err != nil {
		return nil, err
	}

	pool, err := pgxpool.NewWithConfig(ctx, poolConfig)
	if err != nil {
		return nil, err
	}

	if err := pool.Ping(ctx); err != nil {
		return nil, err
	}

	db := stdlib.OpenDBFromPool(pool)
	defer db.Close()

	if err := goose.SetDialect("postgres"); err != nil {
		return nil, err
	}

	if err := goose.Up(db, config.MigrationsDir); err != nil {
		db.Close()
		return nil, err
	}

	return pool, nil
}
