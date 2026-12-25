//go:build wireinject

package main

import (
	"github.com/google/wire"
)

func InitializeApp() (*App, error) {
	wire.Build(
		ProvideConfig,
		ProvideLogger,
		ProvideMetrics,
		ProvideDatabase,
		ProvideAuthVerifier,
		ProvideS3ClientConfig,
		ProvidePushSender,
		ProvideServer,
		wire.Struct(new(App), "*"),
	)
	return nil, nil
}
