package application

import (
	"context"
	"errors"
	"fmt"
	"net/http"

	"go.uber.org/zap"

	"videosvc/internal/config"
	"videosvc/internal/hub"
	"videosvc/internal/server"
	"videosvc/internal/server/middleware"
)

type Gateway struct {
	server *http.Server
	logger *zap.Logger
}

type GatewayConfig struct {
	Gateway config.Gateway
	App     config.App
}

func NewGateway(
	cfg GatewayConfig,
	logger *zap.Logger,
) *Gateway {
	const op = "gateway.New"

	hub, err := hub.New(hub.InMemoryHubType, nil)
	if err != nil {
		logger.Fatal("failed to create hub", zap.Error(err))
	}

	httpHandler := server.NewHandler(
		cfg.App.AppCallbackURL, // string
		hub,                    // hub.Hub
		logger,                 // *zap.Logger
	)

	staticHandler := server.NewStaticFileHandler()

	loggingMiddleware := middleware.NewLoggingInterceptor(logger)

	router := server.NewRouter(
		httpHandler,
		staticHandler,
		loggingMiddleware.Intercept,
	)
	router.SetupRoutes()

	srv := &http.Server{
		Addr:    fmt.Sprintf("%s:%d", cfg.Gateway.Host, cfg.Gateway.Port),
		Handler: router.Router,
	}

	return &Gateway{
		server: srv,
		logger: logger,
	}
}

func (a *Gateway) MustStart() {
	if err := a.start(); err != nil {
		panic(err)
	}
}

func (a *Gateway) start() error {
	const op = "gatewayapp.Application.start"

	a.logger.
		With(zap.String("operation", op)).
		Info("starting API Gateway application")

	if err := a.server.ListenAndServe(); err != nil {
		if errors.Is(err, http.ErrServerClosed) {
			return nil
		}

		return fmt.Errorf("%s: failed to start server: %w", op, err)
	}

	return nil
}

func (a *Gateway) Shutdown() {
	const op = "gatewayapp.Application.Shutdown"

	a.logger.
		With(zap.String("operation", op)).
		Info("shutting down")

	ctx := context.Background()
	if err := a.server.Shutdown(ctx); err != nil {
		a.logger.
			With(zap.String("operation", op)).
			Error("failed to shutdown", zap.Error(err))
	}
}
