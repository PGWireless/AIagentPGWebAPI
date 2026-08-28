package v2

import (
	khttp "github.com/go-kratos/kratos/v2/transport/http"
	"github.com/pinguo-icc/kratos-template-bff/internal/infrastructure/server"
)

// OATool exposes the server-owned OA tool catalog.
type OATool struct{}

func (o *OATool) Routes(r *khttp.Router) {
	r.GET("/list", server.HandlerFunc(o.List), RequireOACookie)
}

type OAToolListResponse struct {
	Tools []OAToolItem `json:"tools"`
}

type OAToolItem struct {
	ID      string `json:"id"`
	Name    string `json:"name"`
	IconURL string `json:"iconUrl"`
	URL     string `json:"url"`
}

func (o *OATool) List(ctx Context) (any, error) {
	return OAToolListResponse{Tools: []OAToolItem{
		{
			ID:      "tool-1",
			Name:    "AI-API Key 管理",
			IconURL: "https://oa-ai.pinguo.cn/logo.png",
			URL:     "https://oa-ai.pinguo.cn",
		},
		{
			ID:      "tool-2",
			Name:    "图灵精修-ERP管理后台",
			IconURL: "https://turing-scrm.pinguo.cn/logo.webp",
			URL:     "https://turing-scrm.pinguo.cn",
		},
		{
			ID:      "tool-3",
			Name:    "会议室预定",
			IconURL: "https://example.com/icon.png",
			URL:     "http://oa.camera360.com/reservation",
		}}}, nil
}
