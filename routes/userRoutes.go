package routes

import (
	"social-app/controllers"
	"social-app/middleware"

	"github.com/gofiber/fiber/v3"
)

func SetupUserRoutes(app *fiber.App) {
	users := app.Group("/users")
	user := users.Group("/:id")
	user.Get("/", controllers.GetUserById)
	user.Patch("/", middleware.AuthMiddleware, controllers.UpdateUser)
	user.Patch("/following", middleware.AuthMiddleware, controllers.FollowingUser)

}
