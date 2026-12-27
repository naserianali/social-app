package controllers

import (
	"context"
	"social-app/database"
	"social-app/models"
	"time"

	"github.com/gofiber/fiber/v3"
	"go.mongodb.org/mongo-driver/v2/bson"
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
