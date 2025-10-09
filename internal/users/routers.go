package users

import (
	"bot/internal/database/models"

	"github.com/gofiber/fiber/v2"
)

func (u *users) registerHandler(c *fiber.Ctx) error {
	var body userRequest
	c.BodyParser(&body)

	if result := u.database.First(&models.User{}, "username = ?", body.Username); result.Error == nil {
		c.Status(409)
		return c.SendString("user already exists")
	}

	session := models.Session{SessionKey: generateSessionID()}
	user := models.User{Username: body.Username, Password: hashPass(body.Password), Sessions: []models.Session{session}}
	u.database.Create(&user)

	c.Cookie(&fiber.Cookie{Name: "sessionID", Value: session.SessionKey})

	return c.SendString("Success!")
}

func (u *users) loginHandler(c *fiber.Ctx) error {
	var body userRequest
	c.BodyParser(&body)

	var user models.User
	if result := u.database.First(&user, "username = ?", body.Username); result.Error != nil {
		c.Status(404)
		return c.SendString("user not found")
	}

	session := models.Session{SessionKey: generateSessionID()}
	u.database.Model(&user).Association("Sessions").Append(session)

	c.Cookie(&fiber.Cookie{Name: "sessionID", Value: session.SessionKey})

	return c.SendString("Success!")
}

func (u *users) logoutHandler(c *fiber.Ctx) error {
	session, ok := c.Locals("session").(models.Session)
	if !ok {
		c.Status(401)
		return c.SendString("Unauthorized")
	}

	u.database.Delete(&session)

	c.ClearCookie("sessionID")
	return c.SendString("Success!")
}
