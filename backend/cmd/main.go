package main

import (
	"os"
	"os/signal"
	"syscall"
	"videosvc/cmd/application"
	"videosvc/internal/config"

	"go.uber.org/zap"
)

func main() {
	var (
		cfg    = config.MustLoad()
		logger = setupLogger(cfg.Logger)
		app    = application.New(cfg, logger)
	)

	app.MustStart()
	defer app.Shutdown()

	// make graceful shutdown
	shutdownSig := make(chan os.Signal, 1)
	signal.Notify(shutdownSig, os.Interrupt, syscall.SIGTERM)

	<-shutdownSig
}

func setupLogger(cfg config.Logger) *zap.Logger {
	var (
		logger *zap.Logger
		err    error
	)

	switch cfg.Env {
	case config.LocalEnv:
		logger = zap.NewExample()
	case config.DevEnv:
		loggerCfg := zap.NewDevelopmentConfig()
		loggerCfg.OutputPaths = []string{
			"stdout",
		}

		logger, err = loggerCfg.Build()

	case config.ProdEnv:
		loggerCfg := zap.NewProductionConfig()
		loggerCfg.OutputPaths = []string{
			"stdout",
		}

		logger, err = loggerCfg.Build()
	}

	if err != nil {
		logger = zap.NewExample()
	}

	return logger
}
