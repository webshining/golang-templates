package users

import (
	"github.com/gofiber/fiber/v2"
	"gorm.io/gorm"
)

type users struct {
	database *gorm.DB
}

func New(router fiber.Router, database *gorm.DB) *users {
	r := router.Group("/users")

	users := &users{
		database: database,
	}

	router.Use(users.sessionMiddleware())
	r.Post("/register", users.registerHandler)
	r.Post("/login", users.loginHandler)
	r.Get("/logout", users.logoutHandler)

	return users
}
