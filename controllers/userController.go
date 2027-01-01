package controllers

import (
	"context"
	"errors"
	"slices"
	"social-app/database"
	"social-app/models"
	"sort"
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

// UpdateUser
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

// FollowingUser
// @Summary follow or unfollow user
// @Description follow or unfollow user
// @Tags Users
// @Accept json
// @Produce json
// @Param id path string true "User Id"
// @Param user body models.UpdateUser true "details "
// @Failure 200 {object} map[string]any
// @Failure 400 {object} map[string]any
// @Failure 409 {object} map[string]any
// @security BearerAuth
// @Router /users/{id}/following [patch]
func FollowingUser(c fiber.Ctx) error {
	var UserCollection = database.DB.Collection("users")
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	var FirstUser models.UserModel
	var SecondUser models.UserModel

	FirstUserID, _ := bson.ObjectIDFromHex(c.Params("id"))
	SecondUserID, _ := bson.ObjectIDFromHex(c.Locals("UserId").(string))
	err := UserCollection.FindOne(ctx, bson.M{"_id": FirstUserID}).Decode(&FirstUser)
	err = UserCollection.FindOne(ctx, bson.M{"_id": SecondUserID}).Decode(&SecondUser)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"success": false,
			"error":   "cannot fetch user",
		})
	}
	fuid := c.Params("id")
	suid := c.Locals("UserId").(string)

	if slices.Contains(FirstUser.Followers, suid) {
		i := sort.SearchStrings(FirstUser.Followers, suid)
		FirstUser.Followers = slices.Delete(FirstUser.Followers, i, i+1)
		i = sort.SearchStrings(SecondUser.Following, fuid)
		SecondUser.Following = slices.Delete(SecondUser.Following, i, i+1)
	} else {
		FirstUser.Followers = append(FirstUser.Followers, suid)
		SecondUser.Following = append(SecondUser.Following, fuid)

		//TODO :: Create notification
	}
	updateFirst := bson.M{"followers": FirstUser.Followers}
	updateSecond := bson.M{"following": SecondUser.Following}

	_, err = UserCollection.UpdateOne(ctx, bson.M{"_id": FirstUserID}, bson.M{"$set": updateFirst})
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"success": false,
			"error":   "cannot update first user",
		})
	}
	_, err = UserCollection.UpdateOne(
		ctx,
		bson.M{"_id": SecondUserID},
		bson.M{"$set": updateSecond},
	)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"success": false,
			"error":   "cannot update second user",
		})
	}
	FirstUser.Followers = updateFirst["followers"].([]string)
	SecondUser.Following = updateSecond["following"].([]string)
	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"success": true,
		"data": fiber.Map{
			"first_user":  FirstUser,
			"second_user": SecondUser,
		},
	})
}

// GetSugUser
// @Summary get suggested users
// @Description get suggested users
// @Tags Users
// @Accept json
// @Produce json
// @Param user body models.UpdateUser true "details "
// @Failure 200 {object} map[string]any
// @Failure 400 {object} map[string]any
// @Failure 409 {object} map[string]any
// @security BearerAuth
// @Router /users/suggestion [Get]
func GetSugUser(c fiber.Ctx) error {
	var UserCollection = database.DB.Collection("users")
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	var MainUser models.UserModel
	var AllSugUsers []models.UserModel

	MainUserHex := c.Params("UserId")
	MainUserId, err := bson.ObjectIDFromHex(MainUserHex)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"success": false,
			"error":   "invalid user id",
		})
	}
	err = UserCollection.FindOne(ctx, bson.M{"_id": MainUserId}).Decode(&MainUser)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"success": false,
			"error":   "cannot fetch user",
			"detail":  err.Error(),
		})
	}
	var FollowingIds []bson.ObjectID
	FollowingSet := make(map[string]bool)
	for _, idStr := range MainUser.Following {
		FollowingSet[idStr] = true
		if oid, err := bson.ObjectIDFromHex(idStr); err == nil {
			FollowingIds = append(FollowingIds, oid)
		}
	}
	if len(FollowingIds) == 0 {
		return c.Status(fiber.StatusOK).JSON(fiber.Map{
			"success": true,
			"data":    []models.UserModel{},
		})
	}
	cursor, err := UserCollection.Find(ctx, bson.M{"_id": bson.M{"$in": FollowingIds}}, nil)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"success": false,
			"error":   "cannot fetch following users",
		})
	}
	defer cursor.Close(ctx)
	var FollowingUsers []models.UserModel
	if err := cursor.All(ctx, &FollowingUsers); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"success": false,
			"error":   "cannot decode following users",
		})
	}
	ExcludeID := c.Query("id")
	SuggestedSet := make(map[string]bool)
	var SuggestedOIDs []bson.ObjectID
	for _, u := range FollowingUsers {
		for _, idStr := range u.Following {
			if idStr == MainUserHex || idStr == ExcludeID || FollowingSet[idStr] || SuggestedSet[idStr] {
				continue
			}
			if oid, err := bson.ObjectIDFromHex(idStr); err == nil {
				SuggestedSet[idStr] = true
				SuggestedOIDs = append(SuggestedOIDs, oid)
			}
		}
	}
	if len(SuggestedOIDs) == 0 {
		return c.Status(fiber.StatusOK).JSON(fiber.Map{
			"success": true,
			"data":    []models.UserModel{},
		})
	}
	SugCursor, err := UserCollection.Find(ctx, bson.M{"_id": bson.M{"$in": SuggestedOIDs}})
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"success": false,
			"error":   "cannot fetch suggested users",
		})
	}
	defer SugCursor.Close(ctx)
	if err := SugCursor.All(ctx, &AllSugUsers); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"success": false,
			"error":   "cannot decode suggested users",
		})
	}
	if AllSugUsers == nil {
		AllSugUsers = []models.UserModel{}
	}

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"success": true,
		"data":    AllSugUsers,
	})
}
