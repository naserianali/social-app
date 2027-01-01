package validation

import (
	"social-app/models"

	"github.com/go-playground/validator/v10"
	"github.com/gofiber/fiber/v3"
)

var ValidatorPost = validator.New()

func ValidatePost(c fiber.Ctx) error {
	var errors []models.IError
	var body models.Post
	if err := c.Bind().Body(body); err != nil {
		return err
	}
	err := ValidatorPost.Struct(body)
	if err != nil {
		for _, err := range err.(validator.ValidationErrors) {
			var el models.IError
			el.Field = err.Field()
			el.Tag = err.Tag()
			errors = append(errors, el)
		}
		return c.Status(fiber.StatusBadRequest).JSON(errors)
	}
	return c.Next()

}
