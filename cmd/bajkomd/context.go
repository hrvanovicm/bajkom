package main

import (
	"log/slog"

	"github.com/labstack/echo/v4"
	"go.mongodb.org/mongo-driver/mongo"

	"github.com/hrvanovicm/bajkom/infra/config"
	"github.com/hrvanovicm/bajkom/infra/platform"
)

type Context struct {
	*platform.Base
}

func NewContext(c echo.Context, db *mongo.Database, log *slog.Logger, cfg *config.Config, metrics *platform.Metrics) *Context {
	return &Context{
		Base: platform.NewBase(c, db, log, cfg, nil, metrics),
	}
}
