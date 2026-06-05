package repository

import (
	"context"
	"time"

	"goapp/models"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

type FileRepo struct {
	collection *mongo.Collection
}

func NewFileRepo(db *mongo.Database) *FileRepo {
	return &FileRepo{
		collection: db.Collection("files"),
	}
}

func (r *FileRepo) Create(file *models.File) error {
	file.CreatedAt = time.Now()
	file.UpdatedAt = time.Now()
	file.ID = primitive.NewObjectID()

	_, err := r.collection.InsertOne(context.Background(), file)
	return err
}

func (r *FileRepo) FindByID(id string) (*models.File, error) {
	objectID, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		return nil, err
	}

	var file models.File
	err = r.collection.FindOne(context.Background(), bson.M{
		"_id":       objectID,
		"deletedAt": bson.M{"$exists": false},
	}).Decode(&file)

	if err != nil {
		return nil, err
	}
	return &file, nil
}

func (r *FileRepo) FindByIDAndUserID(fileID, userID string) (*models.File, error) {
	fileObjectID, err := primitive.ObjectIDFromHex(fileID)
	if err != nil {
		return nil, err
	}

	userObjectID, err := primitive.ObjectIDFromHex(userID)
	if err != nil {
		return nil, err
	}

	var file models.File
	err = r.collection.FindOne(context.Background(), bson.M{
		"_id":       fileObjectID,
		"userId":    userObjectID,
		"deletedAt": bson.M{"$exists": false},
	}).Decode(&file)

	if err != nil {
		return nil, err
	}
	return &file, nil
}

func (r *FileRepo) Delete(id string) error {
	objectID, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		return err
	}

	now := time.Now()
	_, err = r.collection.UpdateOne(
		context.Background(),
		bson.M{"_id": objectID},
		bson.M{"$set": bson.M{"deletedAt": now, "updatedAt": now}},
	)
	return err
}

func (r *FileRepo) GetFilesByUserID(userID string) ([]models.File, error) {
	userObjectID, err := primitive.ObjectIDFromHex(userID)
	if err != nil {
		return nil, err
	}

	cursor, err := r.collection.Find(context.Background(), bson.M{
		"userId":    userObjectID,
		"deletedAt": bson.M{"$exists": false},
	})
	if err != nil {
		return nil, err
	}
	defer cursor.Close(context.Background())

	var files []models.File
	if err = cursor.All(context.Background(), &files); err != nil {
		return nil, err
	}
	return files, nil
}
