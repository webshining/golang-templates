package todos

import (
	"bot/internal/database/models"
	"strconv"

	"github.com/gofiber/fiber/v2"
)

func (t *todos) getHandler(c *fiber.Ctx) error {
	session, ok := c.Locals("session").(models.Session)
	if !ok {
		c.Status(401)
		return c.SendString("Unauthorized")
	}

	var todos []models.Todo
	t.database.Find(&todos, "user_id = ?", session.UserID)

	return c.JSON(todos)
}

func (t *todos) createHandler(c *fiber.Ctx) error {
	session, ok := c.Locals("session").(models.Session)
	if !ok {
		c.Status(401)
		return c.SendString("Unauthorized")
	}

	var body createRequest
	c.BodyParser(&body)

	t.database.Create(&models.Todo{Text: body.Text, UserID: session.UserID})

	return c.SendString("Success!")
}

func (t *todos) updateHandler(c *fiber.Ctx) error {
	session, ok := c.Locals("session").(models.Session)
	if !ok {
		c.Status(401)
		return c.SendString("Unauthorized")
	}

	var body updateRequest
	c.BodyParser(&body)

	id, _ := strconv.Atoi(c.Params("id"))
	var todo models.Todo
	if result := t.database.First(&todo, "id = ? AND user_id = ?", id, session.UserID); result.Error != nil {
		c.Status(404)
		return c.SendString("Todo not found")
	}

	if body.Text != nil {
		todo.Text = *body.Text
	}
	if body.Done != nil {
		todo.Done = *body.Done
	}
	t.database.Save(&todo)

	return c.SendString("Success!")
}

func (t *todos) deleteHandler(c *fiber.Ctx) error {
	_, ok := c.Locals("session").(models.Session)
	if !ok {
		c.Status(401)
		return c.SendString("Unauthorized")
	}

	id, _ := strconv.Atoi(c.Params("id"))
	t.database.Delete(&models.Todo{}, "id = ?", id)

	return c.SendString("Success!")
}
