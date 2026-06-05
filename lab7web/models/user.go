package models

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type User struct {
	ID           primitive.ObjectID  `bson:"_id,omitempty" json:"id"`
	Email        string              `bson:"email" json:"email"`
	Password     string              `bson:"password" json:"-"`
	YandexID     string              `bson:"yandexId,omitempty" json:"yandexId,omitempty"`
	AvatarFileID *primitive.ObjectID `bson:"avatarFileId,omitempty" json:"avatarFileId,omitempty"`
	DisplayName  string              `bson:"displayName,omitempty" json:"displayName,omitempty"`
	Bio          string              `bson:"bio,omitempty" json:"bio,omitempty"`
	CreatedAt    time.Time           `bson:"createdAt" json:"createdAt"`
	UpdatedAt    time.Time           `bson:"updatedAt" json:"updatedAt"`
	DeletedAt    *time.Time          `bson:"deletedAt,omitempty" json:"deletedAt,omitempty"`
}
