package routes

import (
	"social-app/controllers"

	"github.com/gofiber/fiber/v3"
)

func SetupUserRoutes(app *fiber.App) {
	users := app.Group("/users")
	user := users.Group("/:id")
	user.Get("/", controllers.GetUserById)

}
