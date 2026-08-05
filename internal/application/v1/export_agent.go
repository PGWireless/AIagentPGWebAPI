package v1

import (
	khttp "github.com/go-kratos/kratos/v2/transport/http"
	opmapi "github.com/pinguo-icc/operational-materials-v2-svc/api"

	"github.com/pinguo-icc/kratos-template-bff/internal/infrastructure/server"
)

const exportAgentPositionCode = "systemAgent"

type ExportAgentService struct {
	MaterialPositions *MaterialPositions
}

// Routes 注册会话相关路由。
func (c *ExportAgentService) Routes(r *khttp.Router) {
	conversations := r.Group("/export-agents")
	conversations.GET("/categories", server.HandlerFunc(c.Categories))
	conversations.GET("/agents", server.HandlerFunc(c.Agents))
}

func (c *ExportAgentService) Agents(ctx Context) (interface{}, error) {
	rsp, err := c.MaterialPositions.materials(ctx, exportAgentPositionCode, func(request *opmapi.PlaceMaterialsRequest) {
		request.ReturnCurrPlan = true
	})
	if err != nil {
		return nil, err
	}
	data := rsp.(*MaterialResponse)
	if len(data.Items) == 0 {
		return map[string]interface{}{
			"items": []interface{}{},
		}, nil
	}
	for _, item := range data.Items[0].Items {
		delete(item.V, "agentConfig")
	}
	return map[string]interface{}{
		"items": data.Items[0].Items,
	}, nil
}

func (c *ExportAgentService) Categories(ctx Context) (interface{}, error) {
	rsp, err := c.MaterialPositions.categories(ctx, exportAgentPositionCode, func(request *opmapi.PlaceCategoriesRequest) {
		request.ReturnCurrPlan = true
	})
	if err != nil {
		return nil, err
	}
	data := rsp.(*CategoryResponse)
	if len(data.Items) == 0 {
		return map[string]interface{}{
			"items": []interface{}{},
		}, nil
	}
	return map[string]interface{}{
		"items": data.Items[0].Items,
	}, nil
}
