package server

import (
	"net/http"

	"bajkom.ba/bajkom/internal/health"

	"github.com/labstack/echo/v4"
)

type Server struct {
	router *echo.Echo
	config Config
}

type Config struct {
	Address string
}

func New(c Config) *Server {
	e := echo.New()

	RegisterRoutes(e)

	return &Server{
		router: e,
		config: c,
	}
}

func (s *Server) Start() {
	if err := s.router.Start(s.config.Address); err != nil {
		panic(err)
	}
}

func RegisterRoutes(e *echo.Echo) {
	e.GET("/health", echo.WrapHandler(http.HandlerFunc(health.IndexHandler)))
}
