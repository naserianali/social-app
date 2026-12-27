package routes

import (
	"social-app/controllers"
	"social-app/validation"

	"github.com/gofiber/fiber/v3"
)

func SetupRoutes(app *fiber.App) {
	users := app.Group("/users")
	users.Post("/signup", validation.ValidateUser, controllers.Register)
	users.Post("/signin", validation.ValidateUser, controllers.Login)
}
