package users

import (
	"github.com/gofiber/fiber/v2"
	"gorm.io/gorm"
)

type users struct {
	router   *fiber.App
	database *gorm.DB
}

func New(database *gorm.DB) *users {
	return &users{
		router:   fiber.New(),
		database: database,
	}
}
