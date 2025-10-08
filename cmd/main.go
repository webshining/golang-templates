package main

import (
	"bot/internal/api"
	"bot/internal/config"
	"bot/internal/database"
	"bot/internal/database/models"
	"bot/internal/logger"
	"bot/internal/users"
	"fmt"

	"github.com/gofiber/fiber/v2"
)

func main() {
	logger := logger.New()
	config := config.MustLoad(logger)

	database := database.MustConnect(config.Database, logger)
	database.AutoMigrate(&models.User{}, &models.Todo{})

	app := fiber.New()

	api := api.New(app, config.Server, logger)
	users := users.New(database)
	api.RegisterRouter(users)

	app.Listen(fmt.Sprintf("%s:%d", config.Server.Host, config.Server.Port))
}
