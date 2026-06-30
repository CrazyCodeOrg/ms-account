package storage

import (
	"context"
	"database/sql"
	"fmt"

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

func NewPostgresDb(ctx context.Context, config PostgresConfig) (*sql.DB, error) {
	dsnString := fmt.Sprintf(
		"postgres://%s:%s@%s:%s/%s?sslmode=%s",
		config.Username,
		config.Password,
		config.Host,
		config.Port,
		config.Database,
		config.SSLMode,
	)

	db, _ := sql.Open("pgx", dsnString)

	if err := db.PingContext(ctx); err != nil {
		return nil, err
	}

	if err := goose.SetDialect("postgres"); err != nil {
		return nil, err
	}

	if err := goose.Up(db, config.MigrationsDir); err != nil {
		return nil, err
	}

	return db, nil
}
