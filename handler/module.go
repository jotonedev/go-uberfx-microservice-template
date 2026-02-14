package handler

import (
	"go-microservice-template/handler/health"
	"go-microservice-template/server/http"

	"go.uber.org/fx"
)

func asHTTPRoute(f any) any {
	return fx.Annotate(
		f,
		fx.As(new(http.Route)),
		fx.ResultTags(`group:"http-routes"`),
	)
}

func asGRPCHandler(f any) any {
	return fx.Annotate(
		f,
		fx.ResultTags(`group:"grpc-handlers"`),
	)
}

var Module = fx.Module("handler",
	fx.Provide(
		asHTTPRoute(health.New),
		asGRPCHandler(health.NewGRPC),
	),
)
