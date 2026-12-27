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
)

// GetUserById
// @Summary get user by id
// @Description get user by id
// @Tags Users
// @Accept json
// @Produce json
// @Param id path string true "User ID"
// @Success 201 {object} models.UserModel
// @Failure 400 {object} map[string]any
// @Failure 409 {object} map[string]any
// @Router /users/{id} [get]
func GetUserById(c fiber.Ctx) error {
	var UserCollection = database.DB.Collection("users")
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	var User models.UserModel
	objId, err := bson.ObjectIDFromHex(c.Params("id"))
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"success": false,
			"error":   "invalid user id",
		})
	}
	//strId := c.Params('id')
	err = UserCollection.FindOne(ctx, bson.M{"_id": objId}).Decode(&User)
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"success": false,
			"message": "user not found",
		})
	}
	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"success": true,
		"data":    User,
		"posts":   []string{},
	})
}

// UpdateUSer
// @Summary update a user
// @Description update a user
// @Tags Users
// @Accept json
// @Produce json
// @Param id path string true "User Id"
// @Param user body models.UpdateUser true "details "
// @Success 201 {object} models.UserModel
// @Failure 400 {object} map[string]any
// @Failure 409 {object} map[string]any
// @security BearerAuth
// @Router /users/{id} [patch]
func UpdateUser(c fiber.Ctx) error {
	UserCollection := database.DB.Collection("users")
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	exUserId, ok := c.Locals("UserId").(string)
	if !ok || exUserId == "" {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
			"success": false,
			"error":   "Unauthorized",
		})
	}
	if exUserId != c.Params("id") {
		return c.Status(fiber.StatusForbidden).JSON(fiber.Map{
			"success": false,
			"error":   "You are not authorized to modify this user",
		})
	}
	UserID, err := bson.ObjectIDFromHex(c.Params("id"))
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"success": false,
			"error":   "invalid user id",
		})
	}
	var payload models.UpdateUser
	if err := c.Bind().Body(&payload); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"success": false,
			"error":   "invalid user data",
		})
	}
	setFields := bson.M{}
	fullName := strings.TrimSpace(payload.FirstName + " " + payload.LastName)
	if fullName != "" {
		setFields["name"] = payload.FirstName + " " + payload.LastName
	}
	if payload.ImageUrl != "" {
		setFields["imageUrl"] = payload.ImageUrl
	}
	if payload.Bio != "" {
		setFields["bio"] = payload.Bio
	}

	if len(setFields) > 0 {
		result, err := UserCollection.UpdateOne(ctx, bson.M{"_id": UserID}, bson.M{"$set": setFields})
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
				"success": false,
				"message": "cannot update user",
				"error":   err.Error(),
			})
		}
		if result.MatchedCount == 0 {
			return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
				"success": false,
				"error":   "user not found",
			})
		}
	}

	var updateUser models.UpdateUser
	err = UserCollection.FindOne(ctx, bson.M{"_id": UserID}).Decode(&updateUser)
	if err != nil {
		if errors.Is(err, mongo.ErrNoDocuments) {
			return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
				"success": false,
				"error":   "user not found",
			})
		}
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"success": false,
			"message": "cannot fetch updated user",
			"error":   err.Error(),
		})
	}
	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"success": true,
		"data":    updateUser,
		"posts":   []string{},
	})
}
