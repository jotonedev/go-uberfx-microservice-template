package server

import (
	"go-microservice-template/server/grpc"
	"go-microservice-template/server/http"
	"go.uber.org/fx"
)

var Module = fx.Module("server",
	http.Module,
	grpc.Module,
)
