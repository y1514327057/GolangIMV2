package main

import (
	"context"
	"golangim/internal/config"
	"golangim/internal/database"
	"golangim/internal/token"
	"log"
	"time"
)

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}
	tokens, err := token.NewManager(cfg.JWTSecret, 2*time.Hour)
	if err != nil {
		return err
	}
	//超时控制
	ctx, cancel := context.WithTimeout(
		context.Background(),
		5*time.Second,
	)
	//MysqlDB
	db, err := database.OpenMySQL(ctx, cfg.MySQLDSN)
	cancel()
	if err != nil {
		return err
	}

	sqlDB, err := db.DB()
	if err != nil {
		return err
	}
	defer sqlDB.Close()

	log.Println("MySQL connected")
	//
	router := buildRouter(db, tokens, cfg)
	return router.Run("0.0.0.0:8080")
}
