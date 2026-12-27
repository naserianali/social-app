package validation

import (
	"errors"
	"social-app/models"

	"github.com/go-playground/validator/v10"
	"github.com/gofiber/fiber/v3"
)

var Validator = validator.New()

func formatValidationErrors(err error) []*models.IError {
	var validationErrs validator.ValidationErrors
	if !errors.As(err, &validationErrs) {
		return nil
	}
	errs := make([]*models.IError, 0, len(validationErrs))
	for _, fe := range validationErrs {
		errs = append(errs, &models.IError{
			Field: fe.Field(),
			Tag:   fe.Tag(),
		})
	}
	return errs
}

func ValidateRegister(c fiber.Ctx) error {
	var body models.CreateUser
	if err := c.Bind().Body(&body); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "invalid request body",
		})
	}
	if err := Validator.Struct(body); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(formatValidationErrors(err))
	}
	return c.Next()
}

func ValidateLogin(c fiber.Ctx) error {
	var body models.LoginUser
	if err := c.Bind().Body(&body); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "invalid request body",
		})
	}
	if err := Validator.Struct(body); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(formatValidationErrors(err))
	}
	return c.Next()
}
