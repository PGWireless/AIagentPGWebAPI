package v1

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"sync"

	kerr "github.com/go-kratos/kratos/v2/errors"
	"github.com/go-kratos/kratos/v2/log"
	khttp "github.com/go-kratos/kratos/v2/transport/http"

	"github.com/pinguo-icc/kratos-template-bff/internal/infrastructure/server"
)

// NewSSEService 基于 sseGatewayUrl 配置环境变量构建 SSE 转发服务。
// 主要用于测试，正式的直接走的消息中心服务。
func NewSSEService() *SSEService {
	return &SSEService{
		SSEGatewayURL: "http://msg-center-api-dev.pinguo.cn/v1/sse/gateway",
		logger:        log.DefaultLogger,
	}
}

// SSEService 将 SSE 事件流透传到消息中心网关。
type SSEService struct {
	SSEGatewayURL string // 例如 http://msg-center-api-dev.pinguo.cn/v1/sse/gateway

	logger log.Logger
	once   sync.Once
	target *url.URL
	client *http.Client
	data   sync.Map
}

// Routes 注册 SSE 相关路由。
func (c *SSEService) Routes(r *khttp.Router) {
	r.GET("/stream", c.Proxy)
	r.POST("/stream/{id}", server.HandlerFunc(c.Collect))
	r.GET("/stream/{id}", server.HandlerFunc(c.ReadCollect))
}

func (c *SSEService) ReadCollect(ctx Context) (any, error) {
	id := ctx.Vars().Get("id")
	v, ok := c.data.Load(id)
	if !ok {
		return []string{}, nil
	}
	items := []interface{}{}
	for _, line := range v.([]string) {
		data := map[string]any{}
		err := json.Unmarshal([]byte(line), &data)
		if err != nil {
			return nil, err
		}
		items = append(items, data)
	}
	return items, nil
}

func (c *SSEService) Collect(ctx Context) (any, error) {
	id := ctx.Vars().Get("id")
	v, ok := c.data.Load(id)

	body, err := io.ReadAll(ctx.Request().Body)
	if err != nil {
		return nil, err
	}

	if !ok {
		data := []string{}
		data = append(data, string(body))
		c.data.Store(id, data)
	} else {
		v := v.([]string)
		v = append(v, string(body))
		c.data.Store(id, v)
	}
	return map[string]any{}, nil
}

// Proxy 以流式方式将请求转发到 SSE 网关，并原样透传事件流。
func (c *SSEService) Proxy(ctx khttp.Context) error {
	next := ctx.Middleware(func(_ context.Context, _ any) (any, error) {
		return nil, c.forward(ctx)
	})
	_, err := next(ctx, nil)
	return err
}

func (c *SSEService) forward(ctx khttp.Context) error {
	c.once.Do(c.init)
	if c.target == nil {
		return kerr.ServiceUnavailable("SSE_GATEWAY_UNAVAILABLE", "SSE 网关地址未配置")
	}

	in := ctx.Request()
	allowOrigin := in.Header.Get("Access-Control-Allow-Origin")
	fmt.Println("allowOrigin", allowOrigin)
	// 地址转换：path 固定为网关地址，保留客户的 query 参数。
	target := new(url.URL)
	*target = *c.target
	target.RawQuery = in.URL.RawQuery

	// SSE 为长连接，去掉服务层 30s 上下文超时，避免连接被提前断开。
	outReq, err := http.NewRequestWithContext(
		context.WithoutCancel(in.Context()),
		in.Method,
		target.String(),
		in.Body,
	)
	if err != nil {
		return err
	}
	outReq.Header = in.Header.Clone()
	outReq.Host = c.target.Host

	resp, err := c.client.Do(outReq)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	dst := ctx.Response()
	for key, values := range resp.Header {
		// CORS 头由 BFF 侧统一控制，不透传上游，避免与全局 CORS 冲突。
		if strings.EqualFold(key, "Access-Control-Allow-Origin") ||
			strings.EqualFold(key, "Access-Control-Allow-Credentials") {
			continue
		}
		for _, value := range values {
			dst.Header().Add(key, value)
		}
	}
	dst.WriteHeader(resp.StatusCode)
	log.WithContext(in.Context(), c.logger).Log(
		log.LevelInfo,
		"sse", "gateway 响应启动",
		"status", resp.StatusCode,
		"url", target.String(),
	)
	// 响应头已提交，后续流式转发错误不再返回，避免二次写入已提交的响应体。
	_, _ = io.Copy(&flushWriter{w: dst, logger: c.logger, ctx: in.Context()}, resp.Body)
	log.WithContext(in.Context(), c.logger).Log(log.LevelInfo, "sse", "gateway 响应结束")
	return nil
}

func (c *SSEService) init() {
	c.client = &http.Client{}
	target, err := url.Parse(c.SSEGatewayURL)
	if err != nil {
		return
	}
	c.target = target
}

// flushWriter 在每次写入后立即 flush，保证 SSE 事件实时送达客户端，并记录网关返回的数据。
type flushWriter struct {
	w      http.ResponseWriter
	logger log.Logger
	ctx    context.Context
}

func (fw *flushWriter) Write(p []byte) (int, error) {
	if fw.logger != nil {
		log.WithContext(fw.ctx, fw.logger).Log(log.LevelInfo, "sse", "gateway 返回数据", "data", string(p))
	}
	n, err := fw.w.Write(p)
	if err == nil {
		_ = http.NewResponseController(fw.w).Flush()
	}
	return n, err
}
