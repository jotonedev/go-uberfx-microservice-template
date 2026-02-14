package main

import (
	"os"

	"go-microservice-template/client"
	"go-microservice-template/controller"
	"go-microservice-template/gateway"
	"go-microservice-template/handler"
	"go-microservice-template/server"

	"go.uber.org/fx"
	"go.uber.org/fx/fxevent"
	"go.uber.org/zap"
)

func main() {
	fx.New(
		// Ingress modules
		server.Module,
		// Egress module
		client.Module,
		// Utility modules
		fx.Provide(
			getLogger,
		),
		fx.WithLogger(func(log *zap.Logger) fxevent.Logger {
			return &fxevent.ZapLogger{Logger: log}
		}),

		handler.Module,
		gateway.Module,
		controller.Module,
	).Run()
}

func getLogger() (*zap.Logger, error) {
	if os.Getenv("GO_ENV") == "production" {
		return zap.NewProduction()
	} else {
		return zap.NewDevelopment()
	}
}
