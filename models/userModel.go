package models

import "go.mongodb.org/mongo-driver/v2/bson"

type UserModel struct {
	ID        bson.ObjectID `json:"_id" bson:"_id"`
	Name      string        `json:"name" bson:"name"`
	Email     string        `json:"email" bson:"email" validate:"required,email"`
	ImageUrl  string        `json:"imageUrl" bson:"imageUrl"`
	Bio       string        `json:"bio" bson:"bio"`
	Password  string        `json:"password" bson:"password" validate:"required,password"`
	Followers []string      `json:"followers" bson:"followers"`
	Following []string      `json:"following" bson:"following"`
}
