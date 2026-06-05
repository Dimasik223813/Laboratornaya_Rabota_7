package repository

import (
	"context"
	"time"

	"goapp/models"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

type TokenRepo struct {
	collection *mongo.Collection
}

func NewTokenRepo(db *mongo.Database) *TokenRepo {
	return &TokenRepo{
		collection: db.Collection("refresh_tokens"),
	}
}

func (r *TokenRepo) Save(token *models.RefreshToken) error {
	token.ID = primitive.NewObjectID()
	token.CreatedAt = time.Now()
	token.UpdatedAt = time.Now()

	_, err := r.collection.InsertOne(context.Background(), token)
	return err
}

func (r *TokenRepo) FindValid(hash string) (*models.RefreshToken, error) {
	var token models.RefreshToken
	err := r.collection.FindOne(context.Background(), bson.M{
		"tokenHash": hash,
		"revoked":   false,
		"expiresAt": bson.M{"$gt": time.Now()},
	}).Decode(&token)

	if err != nil {
		return nil, err
	}
	return &token, nil
}

func (r *TokenRepo) Update(token *models.RefreshToken) error {
	token.UpdatedAt = time.Now()
	_, err := r.collection.UpdateOne(
		context.Background(),
		bson.M{"_id": token.ID},
		bson.M{"$set": token},
	)
	return err
}

func (r *TokenRepo) RevokeAllByUser(userID string) error {
	objectID, err := primitive.ObjectIDFromHex(userID)
	if err != nil {
		return err
	}

	_, err = r.collection.UpdateMany(
		context.Background(),
		bson.M{"userId": objectID, "revoked": false},
		bson.M{"$set": bson.M{"revoked": true, "updatedAt": time.Now()}},
	)
	return err
}
