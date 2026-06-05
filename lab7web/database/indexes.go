package database

import (
	"context"
	"log"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

func CreateIndexes(db *mongo.Database) error {
	// Индексы для users
	users := db.Collection("users")

	// Уникальный индекс по email
	_, err := users.Indexes().CreateOne(
		context.Background(),
		mongo.IndexModel{
			Keys:    bson.D{{Key: "email", Value: 1}},
			Options: options.Index().SetUnique(true),
		},
	)
	if err != nil {
		log.Printf("Error creating email index: %v", err)
		return err
	}

	// Индекс по yandexId
	_, err = users.Indexes().CreateOne(
		context.Background(),
		mongo.IndexModel{
			Keys: bson.D{{Key: "yandexId", Value: 1}},
		},
	)
	if err != nil {
		log.Printf("Error creating yandexId index: %v", err)
		return err
	}

	// Индекс для soft delete
	_, err = users.Indexes().CreateOne(
		context.Background(),
		mongo.IndexModel{
			Keys: bson.D{{Key: "deletedAt", Value: 1}},
		},
	)
	if err != nil {
		log.Printf("Error creating deletedAt index for users: %v", err)
		return err
	}

	// Индексы для refresh_tokens
	tokens := db.Collection("refresh_tokens")

	// Индекс по tokenHash
	_, err = tokens.Indexes().CreateOne(
		context.Background(),
		mongo.IndexModel{
			Keys: bson.D{{Key: "tokenHash", Value: 1}},
		},
	)
	if err != nil {
		log.Printf("Error creating tokenHash index: %v", err)
		return err
	}

	// Индекс по userId
	_, err = tokens.Indexes().CreateOne(
		context.Background(),
		mongo.IndexModel{
			Keys: bson.D{{Key: "userId", Value: 1}},
		},
	)
	if err != nil {
		log.Printf("Error creating userId index for tokens: %v", err)
		return err
	}

	// Индекс по expiresAt для TTL (автоматическое удаление)
	_, err = tokens.Indexes().CreateOne(
		context.Background(),
		mongo.IndexModel{
			Keys:    bson.D{{Key: "expiresAt", Value: 1}},
			Options: options.Index().SetExpireAfterSeconds(0),
		},
	)
	if err != nil {
		log.Printf("Error creating expiresAt TTL index: %v", err)
		return err
	}

	// Индексы для articles
	articles := db.Collection("articles")

	// Индекс по userId
	_, err = articles.Indexes().CreateOne(
		context.Background(),
		mongo.IndexModel{
			Keys: bson.D{{Key: "userId", Value: 1}},
		},
	)
	if err != nil {
		log.Printf("Error creating userId index for articles: %v", err)
		return err
	}

	// Индекс для soft delete
	_, err = articles.Indexes().CreateOne(
		context.Background(),
		mongo.IndexModel{
			Keys: bson.D{{Key: "deletedAt", Value: 1}},
		},
	)
	if err != nil {
		log.Printf("Error creating deletedAt index for articles: %v", err)
		return err
	}

	// Составной индекс для пагинации (userId + createdAt)
	_, err = articles.Indexes().CreateOne(
		context.Background(),
		mongo.IndexModel{
			Keys: bson.D{
				{Key: "userId", Value: 1},
				{Key: "createdAt", Value: -1},
			},
		},
	)
	if err != nil {
		log.Printf("Error creating compound index for articles: %v", err)
		return err
	}

	log.Println("All indexes created successfully")
	return nil
}
