package config

import (
	"log"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/logger"
)

func SetupApp() *fiber.App {
	app := fiber.New()

	// Middleware logger
	app.Use(logger.New())

	log.Println("Fiber app initialized")
	return app
}
