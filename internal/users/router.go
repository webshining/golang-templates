package users

import (
	"bot/internal/database/models"

	"github.com/gofiber/fiber/v2"
)

type registerRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

func (u *users) Register(c *fiber.Ctx) error {
	var body registerRequest
	c.BodyParser(&body)

	var user models.User
	if err := u.database.First(&user, "username = ?", body.Username); err == nil {
		c.Status(409)
		return c.SendString("user already exists")
	}

	return c.SendString("user created")
}

func (u *users) Router(router fiber.Router) {
	u.router.Post("/register", u.Register)
	router.Mount("/users", u.router)
}
