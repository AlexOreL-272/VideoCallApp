package application

import (
	"videosvc/internal/config"

	"go.uber.org/zap"
)

type Application struct {
	gateway *Gateway
}

func New(
	cfg *config.Config,
	logger *zap.Logger,
) *Application {
	gatewayConfig := GatewayConfig{
		Gateway: cfg.Gateway,
		App:     cfg.App,
	}

	apiGateway := NewGateway(gatewayConfig, logger)

	return &Application{
		gateway: apiGateway,
	}
}

func (a *Application) MustStart() {
	go a.gateway.MustStart()
}

func (a *Application) Shutdown() {
	a.gateway.Shutdown()
}
