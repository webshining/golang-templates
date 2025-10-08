package todos

import (
	"github.com/gofiber/fiber/v2"
	"gorm.io/gorm"
)

type todos struct {
	database *gorm.DB
}

func New(router fiber.Router, database *gorm.DB) *todos {
	r := router.Group("/todos")

	todos := &todos{
		database: database,
	}

	r.Get("", todos.getHandler)

	return todos
}
