package database

import (
	"context"
	"errors"
	"strings"
	"time"

	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
	"go.mongodb.org/mongo-driver/x/mongo/driver/connstring"

	"github.com/hrvanovicm/bajkom/infra/config"
)

const DefaultDatabaseName = "bajkom"

var ErrEmptyMongoURI = errors.New("mongodb uri is required")

func ConnectMongo(ctx context.Context, cfg config.Mongo) (*DB, error) {
	if strings.TrimSpace(cfg.URI) == "" {
		return nil, ErrEmptyMongoURI
	}

	timeout := cfg.ConnectTimeout
	if timeout <= 0 {
		timeout = 10 * time.Second
	}
	connectCtx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	client, err := mongo.Connect(connectCtx, options.Client().ApplyURI(cfg.URI))
	if err != nil {
		return nil, err
	}
	if err := client.Ping(connectCtx, nil); err != nil {
		_ = client.Disconnect(context.Background())
		return nil, err
	}

	name := ResolveDatabaseName(cfg.URI, cfg.Database)
	return NewDB(client, client.Database(name)), nil
}

func ResolveDatabaseName(uri, explicit string) string {
	if strings.TrimSpace(explicit) != "" {
		return explicit
	}
	parsed, err := connstring.Parse(uri)
	if err == nil && strings.TrimSpace(parsed.Database) != "" {
		return parsed.Database
	}
	return DefaultDatabaseName
}
