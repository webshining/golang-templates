package todos

import (
	"bot/internal/database/models"

	"github.com/gofiber/fiber/v2"
)

func (t *todos) getHandler(c *fiber.Ctx) error {
	_, ok := c.Locals("session").(models.Session)
	println(ok)

	return c.SendString("abobe")
}
