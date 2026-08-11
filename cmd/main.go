package main

import (
	"context"
	"log"

	"github.com/CrazyCodeOrg/ms-account/internal/config"
	"github.com/CrazyCodeOrg/ms-account/internal/storage"
)

func main() {
	ctx := context.Background()
	cfg, err := config.NewConfig()
	if err != nil {
		log.Fatal(err)
	}

	pool, err := storage.NewPostgresDb(ctx, cfg.PostgresConfig)
	if err != nil {
		log.Fatal(err)
	}

	db := storage.NewStorage(pool)
	defer func() {
		if err := db.Close(); err != nil {
			log.Println("Error of close database connection", err)
		}
	}()

	log.Println("Connect succsessful")

}
