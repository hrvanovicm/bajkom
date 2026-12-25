package dbm

import (
	"context"
	"time"

	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
	"go.mongodb.org/mongo-driver/mongo/readpref"
)

type DBManager struct {
	conn   string
	client *mongo.Client
}

func New(conn string) *DBManager {
	return &DBManager{
		conn: conn,
	}
}

func (m *DBManager) Connect() error {
	client, err := mongo.Connect(context.Background(), options.Client().ApplyURI(m.conn))
	if err != nil {
		return err
	}

	m.client = client

	if err := m.ping(); err != nil {
		return err
	}

	return nil
}

func (m *DBManager) Close() {
	if m.client != nil {
		_ = m.client.Disconnect(context.Background())
	}
}

func (m *DBManager) ping() error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := m.client.Ping(ctx, readpref.Primary()); err != nil {
		_ = m.client.Disconnect(context.Background())
		return err
	}

	return nil
}
