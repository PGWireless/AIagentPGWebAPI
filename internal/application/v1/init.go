package v1

import (
	"net/url"
	"strings"

	khttp "github.com/go-kratos/kratos/v2/transport/http"

	"github.com/pinguo-icc/kratos-template-bff/internal/infrastructure/server"
)

type Context = *server.RequestContext

// RequestScope acquire request scope
func requestScope(ctx khttp.Context) string {
	const key = "X-Pg-Scope"
	return ctx.Request().Header.Get(key)
}

func customProperties(ctx Context) map[string]string {
	properties := map[string]string{}
	ps, err := url.QueryUnescape(ctx.Form().Get("customProperties"))
	if err != nil {
		return properties
	}
	qs, err := url.ParseQuery(ps)
	if err != nil {
		return properties
	}
	for k, v := range qs {
		properties[k] = strings.Join(v, ",")
	}

	return properties
}
