package database

import (
	"context"

	"go.mongodb.org/mongo-driver/mongo"
)

type DB struct {
	client   *mongo.Client
	database *mongo.Database
}

func NewDB(client *mongo.Client, database *mongo.Database) *DB {
	return &DB{client: client, database: database}
}

func (db *DB) Client() *mongo.Client {
	if db == nil {
		return nil
	}
	return db.client
}

func (db *DB) Database() *mongo.Database {
	if db == nil {
		return nil
	}
	return db.database
}

func (db *DB) Collection(name string) *mongo.Collection {
	if db == nil || db.database == nil {
		return nil
	}
	return db.database.Collection(name)
}

func (db *DB) Ping(ctx context.Context) error {
	if db == nil || db.client == nil {
		return nil
	}
	return db.client.Ping(ctx, nil)
}

func (db *DB) Disconnect(ctx context.Context) error {
	if db == nil || db.client == nil {
		return nil
	}
	return db.client.Disconnect(ctx)
}
