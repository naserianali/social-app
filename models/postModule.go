package models

import (
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
)

type Post struct {
	ID           bson.ObjectID `bson:"_id" json:"id"`
	Creator      string        `json:"creator" bson:"creator"`
	Title        string        `json:"title" bson:"title"`
	Body         string        `json:"body" bson:"body"`
	Name         string        `json:"name" bson:"name"`
	SelectedFile string        `json:"selectedFile" bson:"selectedFile"`
	Likes        []string      `json:"likes" bson:"likes"`
	Comments     []string      `json:"comments" bson:"comments"`
	CreatedAt    time.Time     `json:"createdAt" bson:"createdAt"`
}
