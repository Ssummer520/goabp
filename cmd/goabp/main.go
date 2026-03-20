package main

import (
	"context"
	"log"

	"go.uber.org/zap"

	"github.com/alan/goabp/internal/abp"
	"github.com/alan/goabp/internal/sample"
)

func main() {
	logger, err := zap.NewDevelopment()
	if err != nil {
		log.Fatalf("failed to create logger: %v", err)
	}
	defer logger.Sync() //nolint:errcheck

	webModule := abp.NewWebModule()
	sampleModule := sample.NewModule()
	app := abp.NewApplication(logger, webModule, sampleModule)

	ctx := context.Background()
	if err := app.Init(ctx); err != nil {
		logger.Fatal("failed to init application", zap.Error(err))
	}

	if err := app.Resolve(func(host *abp.WebHost) {
		host.Logger.Info("starting http server", zap.String("addr", ":5000"))
		if err := host.Engine.Run(":5000"); err != nil {
			host.Logger.Fatal("http server stopped", zap.Error(err))
		}
	}); err != nil {
		logger.Fatal("failed to start web host", zap.Error(err))
	}
}
