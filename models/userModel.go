package models

import "go.mongodb.org/mongo-driver/v2/bson"

type UserModel struct {
	ID        bson.ObjectID `json:"_id" bson:"_id,omitempty"`
	Name      string        `json:"name" bson:"name"`
	Email     string        `json:"email" bson:"email" validate:"required,email"`
	ImageUrl  string        `json:"imageUrl" bson:"imageUrl"`
	Bio       string        `json:"bio" bson:"bio"`
	Password  string        `json:"-" bson:"password" validate:"required,min=8"`
	Followers []string      `json:"followers" bson:"followers"`
	Following []string      `json:"following" bson:"following"`
}
type CreateUser struct {
	Email     string `json:"email" validate:"required,email"`
	Password  string `json:"password" validate:"required,min=6"`
	FirstName string `json:"first_name" validate:"required"`
	LastName  string `json:"last_name" validate:"required"`
}

type LoginUser struct {
	Email    string `json:"email" validate:"required,email"`
	Password string `json:"password" validate:"required"`
}

type UpdateUser struct {
	FirstName string `json:"first_name"`
	LastName  string `json:"last_name"`
	ImageUrl  string `json:"image_url"`
	Bio       string `json:"bio"`
}
