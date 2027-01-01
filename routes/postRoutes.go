package routes

import (
	"github.com/gofiber/fiber/v3"
)

func SetupPostRoutes(app *fiber.App) {
	posts := app.Group("/posts")
	posts.Get("/", func(c fiber.Ctx) error {
		return c.Status(fiber.StatusOK).JSON(fiber.Map{
			"success": true,
		})
	})
}
