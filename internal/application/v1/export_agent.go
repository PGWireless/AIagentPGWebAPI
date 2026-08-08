package v1

import (
	"strings"

	khttp "github.com/go-kratos/kratos/v2/transport/http"
	"github.com/pinguo-icc/field-definitions/pkg/fieldvalue2"
	"github.com/pinguo-icc/go-base/v2/ierr"
	opmapi "github.com/pinguo-icc/operational-materials-v2-svc/api"
	agentapi "github.com/pinguo-icc/smart-photo-studio-svc/api/agent"

	"github.com/pinguo-icc/kratos-template-bff/internal/infrastructure/conf"
	"github.com/pinguo-icc/kratos-template-bff/internal/infrastructure/server"
)

const exportAgentPositionCode = "systemAgent"

type ExportAgentService struct {
	*server.Handler
	MaterialPositions *MaterialPositions
}

// Routes 注册会话相关路由。
func (c *ExportAgentService) Routes(r *khttp.Router) {
	conversations := r.Group("/expert-agents")
	conversations.GET("/categories", server.HandlerFunc(c.Categories))
	conversations.GET("/agents", server.HandlerFunc(c.Agents))
	conversations.GET("/feature-tags", server.HandlerFunc(c.FeatureTags))
	conversations.GET("/{id}/detail", server.HandlerFunc(c.GetAgent))
}

func (c *ExportAgentService) GetAgent(ctx Context) (interface{}, error) {
	id := ctx.Vars().Get("id")
	res, err := c.MaterialPositionsClient.MaterialDetail(ctx, &opmapi.MaterialDetailRequest{
		Scope: conf.Scope,
		Ids:   []string{id},
	})
	if err != nil {
		return nil, err
	}
	if len(res.Materials) == 0 {
		return nil, ierr.ErrNotfound
	}
	return res.Materials[0], nil
}

// FeatureTags 返回所有专家 Agent 的 featureTags。
func (c *ExportAgentService) FeatureTags(ctx Context) (interface{}, error) {
	rsp, err := c.StudioAgentClient.GetAgentExportFeatureTags(ctx, &agentapi.GetAgentExportFeatureTagsRequest{})
	if err != nil {
		return nil, err
	}
	return map[string]interface{}{
		"featureTags": rsp.GetFeatureTags(),
	}, nil
}

func (c *ExportAgentService) Agents(ctx Context) (interface{}, error) {
	rsp, err := c.MaterialPositions.materials(ctx, exportAgentPositionCode, func(request *opmapi.PlaceMaterialsRequest) {
		request.ReturnCurrPlan = true
		cates := ctx.Query().Get("categoryId")
		if cates != "" {
			request.Cates = strings.Split(cates, ",")
		}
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
	uniqueItems := []*fieldvalue2.MFieldValue{}
	keys := map[string]struct{}{}
	for _, item := range data.Items[0].Items {
		if _, ok := keys[item.V["id"].String()]; ok {
			continue
		}
		uniqueItems = append(uniqueItems, item)
		keys[item.V["id"].String()] = struct{}{}
	}
	data.Items[0].Items = uniqueItems
	return map[string]interface{}{
		"items": uniqueItems,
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
