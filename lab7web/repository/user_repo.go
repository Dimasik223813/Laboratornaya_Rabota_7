package repository

import (
	"context"
	"time"

	"goapp/models"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

type UserRepo struct {
	collection *mongo.Collection
}

func NewUserRepo(db *mongo.Database) *UserRepo {
	return &UserRepo{
		collection: db.Collection("users"),
	}
}

func (r *UserRepo) Create(user *models.User) error {
	user.CreatedAt = time.Now()
	user.UpdatedAt = time.Now()
	user.ID = primitive.NewObjectID()

	_, err := r.collection.InsertOne(context.Background(), user)
	return err
}

func (r *UserRepo) FindByID(id string) (*models.User, error) {
	objectID, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		return nil, err
	}

	var user models.User
	err = r.collection.FindOne(context.Background(), bson.M{
		"_id":       objectID,
		"deletedAt": bson.M{"$exists": false},
	}).Decode(&user)

	if err != nil {
		return nil, err
	}
	return &user, nil
}

func (r *UserRepo) FindByEmail(email string) (*models.User, error) {
	var user models.User
	err := r.collection.FindOne(context.Background(), bson.M{
		"email":     email,
		"deletedAt": bson.M{"$exists": false},
	}).Decode(&user)

	if err != nil {
		return nil, err
	}
	return &user, nil
}

func (r *UserRepo) FindByYandexID(yandexID string) (*models.User, error) {
	var user models.User
	err := r.collection.FindOne(context.Background(), bson.M{
		"yandexId":  yandexID,
		"deletedAt": bson.M{"$exists": false},
	}).Decode(&user)

	if err != nil {
		return nil, err
	}
	return &user, nil
}

func (r *UserRepo) Update(user *models.User) error {
	user.UpdatedAt = time.Now()
	_, err := r.collection.UpdateOne(
		context.Background(),
		bson.M{"_id": user.ID},
		bson.M{"$set": user},
	)
	return err
}
