package main

import (
	"log"
	"go.uber.org/zap"

	"github.com/gofiber/fiber/v2"
	"github.com/shivam-js/ainyx-go-user-api/config"
	"github.com/shivam-js/ainyx-go-user-api/db/sqlc"
	"github.com/shivam-js/ainyx-go-user-api/internal/routes"
	"github.com/shivam-js/ainyx-go-user-api/internal/logger"
)

func main() {
	cfg := config.LoadConfig()
	logger.InitLogger()

	conn, err := sqlc.NewConnection(cfg)
	if err != nil {
		log.Fatal("Database connection failed: ", err)
	}
	defer conn.Close(nil)

	logger.Log.Info("database connected successfully")

	app := fiber.New()

	routes.SetupRoutes(app, conn)

	logger.Log.Info(
		"server starting",
		zap.String("port", cfg.Port),
	)

	if err := app.Listen(":" + cfg.Port); err != nil {
		log.Fatal(err)
	}
}