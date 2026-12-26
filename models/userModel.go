package models

import "go.mongodb.org/mongo-driver/v2/bson"

type UserModel struct {
	ID        bson.ObjectID `json:"_id" bson:"_id,omitempty"`
	Name      string        `json:"name" bson:"name"`
	Email     string        `json:"email" bson:"email" validate:"required,email"`
	ImageUrl  string        `json:"imageUrl" bson:"imageUrl"`
	Bio       string        `json:"bio" bson:"bio"`
	Password  string        `json:"password" bson:"password" validate:"required,min=8"`
	Followers []string      `json:"followers" bson:"followers"`
	Following []string      `json:"following" bson:"following"`
}

type CreateUser struct {
	Email     string `json:"email" bson:"email" validate:"required,email"`
	Password  string `json:"password" bson:"password" validate:"required,min=8"`
	FirstName string `json:"firstName" bson:"firstName"`
	LastName  string `json:"lastName" bson:"lastName"`
}
