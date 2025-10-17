package main

import (
	"context"
	"log"
	
	"project-2/internal/config"
	"project-2/internal/db"
	"project-2/internal/logger"
	"project-2/internal/route"
	"project-2/pkg/auth"

	"github.com/gofiber/fiber/v2"
)

func main() {
	ctx := context.Background()
	cfg, err := config.InitConfig(&ctx)

	if err != nil {
		log.Fatal("Error loading .env file")
	}

	auth.Init(cfg.ACCESS_KEY, cfg.ACCESS_TIME, cfg.REFRESH_KEY, cfg.REFRESH_TIME)

	dbPool, err := db.Init(&ctx, cfg)

	if err != nil {
		log.Fatal("Error initializing database")
	}

	 logger.Init("internal/logss/app.log")
	app := fiber.New()
	route.Init(&ctx, app, dbPool)
	err = app.Listen(cfg.PORT)

	if err != nil {
		log.Fatal("Error starting server")
	}
}
