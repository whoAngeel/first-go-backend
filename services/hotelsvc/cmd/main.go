package main

import (
	"fmt"
	"hotelsvc/internal/app"
	"hotelsvc/internal/cache"
	"hotelsvc/internal/config"
	"hotelsvc/internal/db"
)

func main() {
	cfg := config.Load()

	// DSN Postgres
	dsn := fmt.Sprintf("postgres://%s:%s@%s:%s/%s",
		cfg.DBUser, cfg.DBPassword, cfg.DBHost, cfg.DBPort, cfg.DBName)
	_ = db.NewPostgres(dsn)

	// Redis
	_ = cache.NewRedis(fmt.Sprintf("%s:%s", cfg.RedisHost, cfg.RedisPort), cfg.RedisPassword)

	// Servidor Gin
	server := app.NewServer()
	server.Run(":8080")
}
