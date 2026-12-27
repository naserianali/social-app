package routes

import (
	"social-app/controllers"
	"social-app/validation"

	"github.com/gofiber/fiber/v3"
)

func SetupAuthRoutes(app *fiber.App) {
	users := app.Group("/auth")
	users.Post("/register", validation.ValidateUser, controllers.Register)
	users.Post("/login", validation.ValidateUser, controllers.Login)
}
