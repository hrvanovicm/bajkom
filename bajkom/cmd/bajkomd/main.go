package main

import (
	"bajkom.ba/bajkom/infra/config"
	"bajkom.ba/bajkom/infra/server"
)

func main() {
	cfg := config.Load()

	srv := server.New(server.Config{
		Address: cfg.ServerConfig.Host + ":" + cfg.ServerConfig.Port,
	})

	srv.Start()
}
