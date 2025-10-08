package users

import (
	"bot/internal/database/models"

	"github.com/gofiber/fiber/v2"
)

type registerRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

func (u *users) registerHandler(c *fiber.Ctx) error {
	var body registerRequest
	c.BodyParser(&body)

	if result := u.database.First(&models.User{}, "username = ?", body.Username); result.Error == nil {
		c.Status(409)
		return c.SendString("user already exists")
	}

	session := models.Session{SessionKey: generateSessionID()}
	user := models.User{Username: body.Username, Password: hashPass(body.Password), Sessions: []models.Session{session}}
	u.database.Create(&user)

	return c.SendString("user created")
}
