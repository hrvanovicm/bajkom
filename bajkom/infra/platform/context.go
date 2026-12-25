package platform

import (
	"log/slog"
	"time"

	"bajkom.ba/bajkom/infra/config"
	"bajkom.ba/bajkom/infra/dbm"

	"github.com/labstack/echo/v4"
)

type Context interface {
	echo.Context
	Config() *config.Config
	DB() *dbm.DBManager
	Log() *slog.Logger
	Clock() time.Time
}

type Base struct {
	echo.Context
	cfg   *config.Config
	db    *dbm.DBManager
	log   *slog.Logger
	clock func() time.Time
}

func NewBase(c echo.Context, cfg *config.Config, db *dbm.DBManager, log *slog.Logger) *Base {
	return &Base{
		Context: c,
		cfg:     cfg,
		db:      db,
		log:     log,
		clock:   time.Now,
	}
}

func (b *Base) Config() *config.Config { return b.cfg }
func (b *Base) DB() *dbm.DBManager     { return b.db }
func (b *Base) Log() *slog.Logger      { return b.log }
func (b *Base) Clock() time.Time       { return b.clock() }
