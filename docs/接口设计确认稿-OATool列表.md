# `GET /v2/oatool/list` 接口设计确认稿

## 1. 目标

新增 OA Tool 列表接口，返回服务端内置的图标名称和 URL 地址。数据暂时直接写在 Go 代码中，不读取任何 config 配置。

## 2. 路由与认证

| 项目 | 约定 |
|---|---|
| Method | `GET` |
| Path | `/v2/oatool/list` |
| Cookie | 使用现有 OA Cookie（`c360_oa_user_info`） |
| 未登录 | HTTP `401`，响应 `{"code":401,"message":"未登录或登录已过期"}` |
| Query 参数 | 无 |

接口会复用现有 `RequireOACookie` 中间件。Cookie 校验通过后，当前版本不使用用户信息做额外过滤，所有已登录用户返回同一份内置列表。

## 3. 成功响应（建议）

HTTP `200`，`Content-Type: application/json`：

```json
{
  "tools": [
    {
      "id": "tool-1",
      "name": "示例工具",
      "iconUrl": "https://example.com/icon.png",
      "url": "https://example.com/tool"
    }
  ]
}
```

字段定义：

| 字段 | 类型 | 说明 |
|---|---|---|
| `tools` | array | 固定图标列表 |
| `tools[].id` | string | 工具唯一标识 |
| `tools[].name` | string | 图标/工具名称 |
| `tools[].iconUrl` | string | 图标 URL |
| `tools[].url` | string | 工具跳转 URL |

列表为空时返回 `{"items":[]}`，不返回 `null`。

## 4. 实现位置建议

- 新增 `internal/application/v2/oatool.go`，定义响应结构、内置列表和 Handler。
- 在 `internal/application/routers.go` 注册 `/v2/oatool` 路由，并为 GET 路由挂载 `RequireOACookie`。
- 在 `internal/application/wire.go` 与生成的 Wire 初始化中注入新的服务结构（如项目当前 Wire 流程要求）。
- 更新 `docs/api.md` 的接口总览和 v2 接口说明。

## 5. 待确认

请在修改代码前确认以下内容：

1. 响应顶层是否采用 `items` 包装；还是直接返回数组 `[{"name":"...","url":"..."}]`？
2. 字段名是否确定为 `name` 和 `url`？
3. 请提供需要写死的完整图标名称及 URL 清单（可直接粘贴 JSON）。
4. URL 是否允许相对路径，还是必须为完整 `http(s)` 地址？

收到确认后再实现接口和测试。
