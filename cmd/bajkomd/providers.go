package main

import (
	"context"
	"log/slog"
	"net/http"
	"strings"

	firebase "firebase.google.com/go/v4"
	"firebase.google.com/go/v4/messaging"
	awsconfig "github.com/aws/aws-sdk-go-v2/aws"
	"github.com/labstack/echo/v4"
	"go.mongodb.org/mongo-driver/mongo"
	"google.golang.org/api/option"

	"github.com/hrvanovicm/bajkom/infra/auth"
	"github.com/hrvanovicm/bajkom/infra/config"
	"github.com/hrvanovicm/bajkom/infra/database"
	"github.com/hrvanovicm/bajkom/infra/platform"
)

type S3ClientConfig struct {
	Region          string
	Endpoint        string
	Bucket          string
	PathStyleAccess bool
	Credentials     awsconfig.CredentialsProvider
}

type PushSender interface {
	Send(ctx context.Context, token, title, body string) error
}

type NoopPushSender struct{}

func (NoopPushSender) Send(context.Context, string, string, string) error {
	return nil
}

type FcmPushSender struct {
	app *firebase.App
}

func (s *FcmPushSender) Send(ctx context.Context, token, title, body string) error {
	if s == nil || s.app == nil || strings.TrimSpace(token) == "" {
		return nil
	}
	client, err := s.app.Messaging(ctx)
	if err != nil {
		return err
	}
	_, err = client.Send(ctx, &messaging.Message{
		Token: token,
		Notification: &messaging.Notification{
			Title: title,
			Body:  body,
		},
	})
	return err
}

func ProvideConfig() (*config.Config, error) {
	return config.Load()
}

func ProvideLogger(cfg *config.Config) *slog.Logger {
	return platform.NewLogger(cfg.Log)
}

func ProvideMetrics(cfg *config.Config) *platform.Metrics {
	return platform.NewMetrics(cfg.Observability.MetricsEnabled)
}

func ProvideDatabase(cfg *config.Config) (*database.DB, error) {
	return database.ConnectMongo(context.Background(), cfg.Mongo)
}

func ProvideAuthVerifier(cfg *config.Config) (*auth.Verifier, error) {
	return auth.NewVerifier(cfg.Keycloak, &http.Client{})
}

func ProvideS3ClientConfig(cfg *config.Config) S3ClientConfig {
	return S3ClientConfig{
		Region:          cfg.Storage.S3.Region,
		Endpoint:        cfg.Storage.S3.Endpoint,
		Bucket:          cfg.Storage.S3.Bucket,
		PathStyleAccess: cfg.Storage.S3.PathStyleAccess,
		Credentials: awsconfig.CredentialsProviderFunc(func(context.Context) (awsconfig.Credentials, error) {
			return awsconfig.Credentials{
				AccessKeyID:     cfg.Storage.S3.AccessKey,
				SecretAccessKey: cfg.Storage.S3.SecretKey,
			}, nil
		}),
	}
}

func ProvidePushSender(cfg *config.Config) (PushSender, error) {
	if cfg == nil || !cfg.Notifications.FCMEnabled {
		return NoopPushSender{}, nil
	}
	app, err := firebase.NewApp(context.Background(), &firebase.Config{
		ProjectID: cfg.Notifications.FCMProjectID,
	}, option.WithCredentialsFile(cfg.Notifications.FCMCredentialsFile))
	if err != nil {
		return nil, err
	}
	return &FcmPushSender{app: app}, nil
}

func ProvideServer(cfg *config.Config, log *slog.Logger, metrics *platform.Metrics, db *database.DB) *echo.Echo {
	return platform.NewServer(cfg, log, metrics, func(c echo.Context) any {
		var mongoDB *mongo.Database
		if db != nil {
			mongoDB = db.Database()
		}
		return NewContext(c, mongoDB, log, cfg, metrics)
	})
}
