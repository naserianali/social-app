package validation

import (
	"social-app/models"

	"github.com/go-playground/validator/v10"
	"github.com/gofiber/fiber/v3"
)

var Validator = validator.New()

func ValidateUser(c fiber.Ctx) error {
	var errors []*models.IError
	var body models.UserModel

	if err := c.Bind().Body(&body); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "invalid request body",
		})
	}

	err := Validator.Struct(body)
	if err != nil {
		for _, err := range err.(validator.ValidationErrors) {
			var el models.IError
			el.Field = err.Field()
			el.Tag = err.Tag()
			errors = append(errors, &el)
		}
		return c.Status(fiber.StatusBadRequest).JSON(errors)
	}
	return c.Next()
}
