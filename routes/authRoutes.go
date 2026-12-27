package routes

import (
	"social-app/controllers"
	"social-app/validation"

	"github.com/gofiber/fiber/v3"
)

func SetupAuthRoutes(app *fiber.App) {
	users := app.Group("/auth")
	users.Post("/register", validation.ValidateRegister, controllers.Register)
	users.Post("/login", validation.ValidateLogin, controllers.Login)
}
