// @title Bajkom API
// @version 1.0
// @description Bajkom event platform API
// @BasePath /api/v1
package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/labstack/echo/v4"

	echoSwagger "github.com/swaggo/echo-swagger"

	_ "github.com/hrvanovicm/bajkom/docs"
	"github.com/hrvanovicm/bajkom/infra/auth"
	"github.com/hrvanovicm/bajkom/infra/config"
	"github.com/hrvanovicm/bajkom/infra/database"
	"github.com/hrvanovicm/bajkom/infra/platform"
)

type App struct {
	Cfg      *config.Config
	Log      *slog.Logger
	DB       *database.DB
	Metrics  *platform.Metrics
	Verifier *auth.Verifier
	Push     PushSender
	S3       S3ClientConfig
	Server   *echo.Echo
}

func main() {
	app, err := InitializeApp()
	if err != nil {
		slog.Error("failed to initialize application", slog.String("error", err.Error()))
		os.Exit(1)
	}

	registerSwagger(app.Server)

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	go func() {
		<-ctx.Done()
		shutdownCtx, cancel := context.WithTimeout(context.Background(), app.Cfg.Server.ShutdownTimeout)
		defer cancel()
		if err := app.Server.Shutdown(shutdownCtx); err != nil {
			app.Log.Error("http server shutdown failed", slog.String("error", err.Error()))
		}
		if err := app.DB.Disconnect(shutdownCtx); err != nil {
			app.Log.Error("database disconnect failed", slog.String("error", err.Error()))
		}
	}()

	server := &http.Server{
		Addr:         app.Cfg.Server.Address(),
		Handler:      app.Server,
		ReadTimeout:  app.Cfg.Server.ReadTimeout,
		WriteTimeout: app.Cfg.Server.WriteTimeout,
	}

	app.Log.Info("starting bajkomd", slog.String("address", app.Cfg.Server.Address()))
	if err := app.Server.StartServer(server); err != nil && !errors.Is(err, http.ErrServerClosed) {
		app.Log.Error("http server failed", slog.String("error", err.Error()))
		os.Exit(1)
	}

	<-ctx.Done()
	time.Sleep(100 * time.Millisecond)
}

func registerSwagger(e *echo.Echo) {
	if e == nil {
		return
	}
	e.GET("/docs/*", echoSwagger.WrapHandler)
}
