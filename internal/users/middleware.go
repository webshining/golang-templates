package users

import (
	"bot/internal/database/models"

	"github.com/gofiber/fiber/v2"
)

func (u *users) sessionMiddleware() fiber.Handler {
	return func(c *fiber.Ctx) error {
		sessionID := c.Cookies("sessionID", "")
		if sessionID != "" {
			var session models.Session
			u.database.First(&session, "session_key = ?", sessionID)
			u.database.Model(&session).Association("Logs").Append(&models.Log{Method: c.Route().Method, Path: c.OriginalURL()})
			c.Locals("session", session)
		}

		return c.Next()
	}
}
