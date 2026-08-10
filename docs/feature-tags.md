# 专家 Agent featureTags 接入文档（前端）

> 服务：`smart-photo-studio-bff`（智能影楼 BFF）
> 面向对象：前端（列表页 / 筛选组件）
> 接口类型：HTTP GET

本文档指导前端接入专家 Agent 的 featureTags 查询接口，用于列表页的筛选与标签展示。

---

## 1. 接口说明

返回所有专家 Agent 的 featureTags（无分页、全量返回）。前端建议在列表页打开时调用一次，用于渲染筛选 Tab 与标签。

| 项 | 值 |
| --- | --- |
| 方法 | `GET` |
| 路径 | `/v1/expert-agents/feature-tags` |
| 入参 | 无（Query、Body 均为空） |
| 认证 | 否（当前 BFF 已注册路由不强制校验 IAM/Bearer Token） |

> URL 前缀：仓库内实际注册前缀为 `/v1`。部署网关若额外增加 `/api` 前缀，以网关配置为准。

---

## 2. 请求示例

### 2.1 Request

```http
GET {BASE_URL}/v1/expert-agents/feature-tags
```

`{BASE_URL}` 表示服务地址，例如 `http://localhost:8000`。

### 2.2 Response（HTTP 200）

```json
{
  "featureTags": [
    { "label": "数据", "value": "data" },
    { "label": "运营", "value": "ops" }
  ]
}
```

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| `featureTags` | array | 专家 Agent 全量 featureTags 列表 |
| `featureTags[].label` | string | 展示标签，用于前端文案展示 |
| `featureTags[].value` | string | 值，用于筛选条件的入参 |

---

## 3. 前端接入建议

### 3.1 调用时机

- 列表页打开时调用一次，获取全量 featureTags，用于渲染筛选 Tab 及标签展示。
- 接口无分页、全量返回；若后续数据量增长，前端可按需缓存（如 sessionStorage 或内存缓存）。

### 3.2 筛选联动

- 用户选中某个 featureTag 后，将其 `value` 作为筛选条件传给列表查询接口（如 `/v1/expert-agents/agents` 的 `categoryId`）。
- 空列表时返回 `featureTags: []`，前端应保证筛选组件可正常渲染空态。

### 3.3 失败处理

失败响应格式：

```json
{
  "code": 500,
  "message": "服务内部错误"
}
```

| HTTP 状态码 | 说明 |
| --- | --- |
| 400 | 请求参数解析失败 |
| 500 | 下游获取 featureTags 失败 |

前端应在此类失败时展示降级空态或重试入口，避免阻塞整页。

---

## 4. 数据链路

```
前端 ──HTTP GET──▶ BFF /v1/expert-agents/feature-tags
                       │
                       └──gRPC──▶ svc agent.AgentService/GetAgentExportFeatureTags
```

BFF 仅为透传聚合层，字段与下游 gRPC 响应保持一致。