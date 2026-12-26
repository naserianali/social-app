package controllers

import (
	"context"
	"errors"
	"social-app/database"
	"social-app/models"
	"strings"
	"time"

	"github.com/gofiber/fiber/v3"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"golang.org/x/crypto/bcrypt"
)

// Register
// @Summary Register new user
// @Description Register a user using password, email, first name, and last name
// @Tags Authentication
// @Accept json
// @Produce json
// @Param user body models.CreateUser true "User registration payload"
// @Success 201 {object} models.UserModel
// @Failure 400 {object} map[string]any
// @Failure 409 {object} map[string]any
// @Router /users/signup [post]
func Register(c fiber.Ctx) error {
	userCollection := database.DB.Collection("users")

	var body models.CreateUser
	if err := c.Bind().Body(&body); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error":   "Invalid request body",
			"details": err.Error(),
		})
	}

	email := strings.ToLower(strings.TrimSpace(body.Email))
	if email == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Email is required",
		})
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	var existingUser models.UserModel
	err := userCollection.FindOne(ctx, bson.D{{Key: "email", Value: email}}).Decode(&existingUser)
	if err == nil {
		return c.Status(fiber.StatusConflict).JSON(fiber.Map{
			"error": "Email already registered",
		})
	}
	if !errors.Is(err, mongo.ErrNoDocuments) {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error":   "Failed to check existing user",
			"details": err.Error(),
		})
	}

	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(body.Password), bcrypt.DefaultCost)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error":   "Failed to hash password",
			"details": err.Error(),
		})
	}

	fullName := strings.TrimSpace(body.FirstName + " " + body.LastName)
	newUser := models.UserModel{
		ID:        bson.NewObjectID(),
		Name:      fullName,
		Email:     email,
		Password:  string(hashedPassword),
		Followers: make([]string, 0),
		Following: make([]string, 0),
	}

	result, err := userCollection.InsertOne(ctx, &newUser)
	if err != nil {
		if mongo.IsDuplicateKeyError(err) {
			return c.Status(fiber.StatusConflict).JSON(fiber.Map{
				"error": "Email already registered",
			})
		}
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error":   "Failed to create new user",
			"details": err.Error(),
		})
	}

	return c.Status(fiber.StatusCreated).JSON(fiber.Map{
		"message": "User registered successfully",
		"id":      result.InsertedID,
	})
}
