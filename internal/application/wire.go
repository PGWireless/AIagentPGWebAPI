package application

import (
	"github.com/google/wire"

	v1 "github.com/pinguo-icc/kratos-template-bff/internal/application/v1"
	v2 "github.com/pinguo-icc/kratos-template-bff/internal/application/v2"
	"github.com/pinguo-icc/kratos-template-bff/internal/infrastructure/server"
)

var ProviderSet = wire.NewSet(
	wire.Struct(new(v1.ExportAgentService), "*"),
	wire.Struct(new(v1.MaterialPositions), "*"),
	wire.Struct(new(v1.Example), "*"),
	wire.Struct(new(v1.Account), "*"),
	wire.Struct(new(v1.Conversation), "*"),
	v2.NewEmailMobileResolver,
	wire.Struct(new(v2.Auth), "*"),
	wire.Struct(new(v2.Login), "*"),
	wire.Struct(new(v2.OATool), "*"),
	wire.Struct(new(RouterDefines), "*"),
	wire.Bind(new(v2.LoginContextBuilder), new(*v1.Account)),
	// NewApp,
	wire.Bind(new(server.Register), new(*RouterDefines)),
	v1.NewSSEService,
)
