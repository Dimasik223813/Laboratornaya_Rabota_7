package models

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type File struct {
	ID           primitive.ObjectID `bson:"_id,omitempty" json:"id"`
	UserID       primitive.ObjectID `bson:"userId" json:"userId"`
	OriginalName string             `bson:"originalName" json:"originalName"`
	ObjectKey    string             `bson:"objectKey" json:"-"` // скрыто в ответах
	Size         int64              `bson:"size" json:"size"`
	MimeType     string             `bson:"mimeType" json:"mimeType"`
	Bucket       string             `bson:"bucket" json:"-"`
	CreatedAt    time.Time          `bson:"createdAt" json:"createdAt"`
	UpdatedAt    time.Time          `bson:"updatedAt" json:"updatedAt"`
	DeletedAt    *time.Time         `bson:"deletedAt,omitempty" json:"deletedAt,omitempty"`
}
