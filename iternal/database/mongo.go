package database

import (
	"context"
	"fmt"

	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"

	"url.sortener/iternal/config"

)

type DB struct {
	client *mongo.Client
}

func Connect(cfg *config.Config) (*DB, error) {
	client, err := mongo.Connect(options.Client().ApplyURI(cfg.MongoURI))
	if err != nil {
		return nil, fmt.Errorf("connect err: %w", err)
	}

	if err := client.Ping(context.Background(), nil); err != nil {
		_ = client.Disconnect(context.Background())
		return nil, fmt.Errorf("mongo ping err: %w", err)
	}

	return &DB{client: client}, nil
}

func (db *DB) Database(name string) *mongo.Database {
	return db.client.Database(name)
}