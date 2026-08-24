package application

import (
	"github.com/gorilla/mux"

	khttp "github.com/go-kratos/kratos/v2/transport/http"

	v1app "github.com/pinguo-icc/kratos-template-bff/internal/application/v1"
	v2app "github.com/pinguo-icc/kratos-template-bff/internal/application/v2"
	"github.com/pinguo-icc/kratos-template-bff/internal/infrastructure/server"
)

type Context = khttp.Context

func PathParam(ctx Context, name string) (val string, ok bool) {
	raws := mux.Vars(ctx.Request())
	val, ok = raws[name]
	return
}

type RouterDefines struct {
	E                  *v1app.Example
	Account            *v1app.Account
	Conversation       *v1app.Conversation
	MaterialPositions  *v1app.MaterialPositions
	ExportAgentService *v1app.ExportAgentService
	SSE                *v1app.SSEService
	V2Auth             *v2app.Auth
	V2Login            *v2app.Login
	V2OATool           *v2app.OATool
}

func (rd *RouterDefines) RouteRegister(r *khttp.Router) {
	v1 := r.Group("/v1", server.GRPCCommonParams)
	{
		{
			rd.SSE.Routes(v1)
			rd.E.Routes(v1)
			rd.Account.Routes(v1)
			rd.Conversation.Routes(v1)
			rd.MaterialPositions.RoutesV2(v1)
			rd.MaterialPositions.RoutesV4(v1)
			rd.ExportAgentService.Routes(v1)
		}
	}
	v2 := r.Group("/v2", server.GRPCCommonParams)
	rd.V2Auth.Routes(v2.Group("/auth"))
	rd.V2Login.Routes(v2.Group("/login"))
	rd.V2OATool.Routes(v2.Group("/oatool"))
}
