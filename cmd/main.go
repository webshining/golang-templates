package main

import (
	"bot/internal/config"
	"bot/internal/database"
	"bot/internal/database/models"
	"bot/internal/logger"
	"bot/internal/todos"
	"bot/internal/users"
	"fmt"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/encryptcookie"
)

func main() {
	logger := logger.New()
	config := config.MustLoad(logger)

	database := database.MustConnect(config.Database, logger)
	database.AutoMigrate(&models.User{}, &models.Todo{}, &models.Session{}, &models.Log{})

	app := fiber.New()
	app.Use(encryptcookie.New(encryptcookie.Config{
		Key: config.Server.Secret,
	}))

	api := app.Group("/api")
	users.New(api, database)
	todos.New(api, database)

	app.Listen(fmt.Sprintf("%s:%d", config.Server.Host, config.Server.Port))
}
