package repository

import (
	"context"
	"time"

	"goapp/models"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

type ArticleRepo struct {
	collection *mongo.Collection
}

func NewArticleRepo(db *mongo.Database) *ArticleRepo {
	return &ArticleRepo{
		collection: db.Collection("articles"),
	}
}

func (r *ArticleRepo) Create(article *models.Article) error {
	article.CreatedAt = time.Now()
	article.UpdatedAt = time.Now()
	article.ID = primitive.NewObjectID()

	_, err := r.collection.InsertOne(context.Background(), article)
	return err
}

func (r *ArticleRepo) FindByID(id string) (*models.Article, error) {
	objectID, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		return nil, err
	}

	var article models.Article
	err = r.collection.FindOne(
		context.Background(),
		bson.M{
			"_id":       objectID,
			"deletedAt": bson.M{"$exists": false},
		},
	).Decode(&article)

	if err != nil {
		return nil, err
	}
	return &article, nil
}

func (r *ArticleRepo) FindByUserID(userID string, page, limit int64) ([]models.Article, int64, error) {
	objectID, err := primitive.ObjectIDFromHex(userID)
	if err != nil {
		return nil, 0, err
	}

	filter := bson.M{
		"userId":    objectID,
		"deletedAt": bson.M{"$exists": false},
	}

	// Подсчет общего количества
	total, err := r.collection.CountDocuments(context.Background(), filter)
	if err != nil {
		return nil, 0, err
	}

	// Пагинация
	skip := (page - 1) * limit
	opts := options.Find().SetSkip(skip).SetLimit(limit).SetSort(bson.M{"createdAt": -1})

	cursor, err := r.collection.Find(context.Background(), filter, opts)
	if err != nil {
		return nil, 0, err
	}
	defer cursor.Close(context.Background())

	var articles []models.Article
	if err = cursor.All(context.Background(), &articles); err != nil {
		return nil, 0, err
	}

	return articles, total, nil
}

func (r *ArticleRepo) Update(id string, update bson.M) error {
	objectID, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		return err
	}

	update["updatedAt"] = time.Now()

	_, err = r.collection.UpdateOne(
		context.Background(),
		bson.M{"_id": objectID},
		bson.M{"$set": update},
	)
	return err
}

func (r *ArticleRepo) Delete(id string) error {
	objectID, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		return err
	}

	now := time.Now()
	_, err = r.collection.UpdateOne(
		context.Background(),
		bson.M{"_id": objectID},
		bson.M{"$set": bson.M{"deletedAt": now}},
	)
	return err
}
