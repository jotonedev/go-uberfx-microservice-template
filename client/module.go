package client

import (
	"go-microservice-template/client/grpc"
	"go-microservice-template/client/http"
	"go.uber.org/fx"
)

var Module = fx.Module("client",
	http.Module,
	grpc.Module,
)
