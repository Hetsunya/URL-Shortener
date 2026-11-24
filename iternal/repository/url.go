package repository

import (
	"context"
	"fmt"

	"go.mongodb.org/mongo-driver/v2/mongo"

	"url.sortener/iternal/model"

)

type URLRepository struct {
	collection *mongo.Collection
}

func NewURLRepository(db *mongo.Database) *URLRepository {
	return &URLRepository{
		collection: db.Collection("urls"),
	}
}

func (r *URLRepository) Create(ctx context.Context, url *model.URL) error {
	_, err := r.collection.InsertOne(ctx, url)
	if err != nil {
		return fmt.Errorf("insert url: %w", err)
	}

	return nil
}

func (r *URLRepository) FindByCode(ctx context.Context, code string) (*model.URL, error) {
	var url model.URL

	err := r.collection.FindOne(ctx, map[string]string{"_id": code}).Decode(&url)
	if err != nil {
		return nil, fmt.Errorf("find url by code: %w", err)
	}

	return &url, nil
}