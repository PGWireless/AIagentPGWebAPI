# 智能影楼 BFF API 文档

本文档覆盖当前服务实际注册的全部 11 条 HTTP 路由。对外接口由 BFF 手工注册，账号和会话数据通过内部 gRPC 服务获取。

> 最后更新：2026-08-13
>
> 路由基准：当前工作区源码及 `go.mod` 锁定的下游 protobuf 定义。
>
> URL 前缀：仓库内实际注册前缀为 `/v1`，不是 `/api/v1`。部署网关若额外增加 `/api` 前缀，以网关配置为准。

## 接口总览

| 12 | GET | `/v2/oatool/list` | 查询 OA Tool 图标及跳转地址 | OA Cookie |

| 编号 | 方法 | 路径 | 说明 | 认证 |
|---|---|---|---|---|
| 0 | GET | `/ping` | 服务健康检查 | 否 |
| 1 | GET | `/v1/example/` | 示例 GET 接口 | 否 |
| 2 | POST | `/v1/example/` | 示例 POST 接口 | 否 |
| 3 | POST | `/v1/account/mobile/verify-code/send` | 发送手机登录验证码 | 否 |
| 4 | GET | `/v1/account/login/tenants` | 查询手机号可登录的租户 | 否 |
| 5 | POST | `/v1/account/login/verify-code` | 手机验证码登录并选择租户 | 否 |
| 6 | POST | `/v1/conversations/list` | 查询会话列表 | Bearer Token |
| 7 | GET | `/v1/conversations/{conversationId}` | 查询会话详情 | Bearer Token |
| 8 | POST | `/v1/conversations/messages/history` | 查询会话历史消息 | Bearer Token |
| 9 | POST | `/v1/conversations/messages/send` | 向已有会话发送消息，或创建会话并发送首条消息 | Bearer Token |
| 10 | POST | `/v1/conversations/upload-credential` | 获取 OSS 上传凭证 | 否 |

## 通用约定

### 请求格式

- POST 请求使用 `Content-Type: application/json`。
- 未特别说明时，请求和响应字段使用 `camelCase`。
- 示例中的 `{BASE_URL}` 表示服务地址，例如 `http://localhost:8000`。
- BFF 当前没有对外注册入站 gRPC Server；文档中的接口均为 HTTP 接口。

### 请求头

账号、示例接口不强制校验请求头。会话接口使用以下请求头：

| Header | 类型 | 是否必填 | 说明 |
|---|---|---|---|
| `Authorization` | string | 是 | 格式必须为 `Bearer <accessToken>`；值取自登录响应 `loginContext.authorization.accessToken` |
| `X-Request-Id` | string | 否 | 请求 ID；未传时由 BFF 自动生成 UUID |
| `Content-Type` | string | 是 | POST JSON 请求使用 `application/json` |

登录接口可传 `X-Client-Fingerprint` 标识浏览器或设备；未传时 BFF 使用 User-Agent 与客户端 IP 生成稳定摘要。该值不需要在后续业务接口中发送。

除 `/ping` 外，服务会在响应中写入链路追踪头：

| Header | 说明 |
|---|---|
| `X-Trace-Id` | HTTP trace filter 写入的链路 ID |
| `Trace-Id` |业务 Handler 写入的链路 ID |

### 成功响应

- 普通业务接口成功时返回 HTTP `200` 和 JSON。
- `/ping` 成功时返回 HTTP `204`，无响应体。
- 直接返回 protobuf Message 的接口采用 protobuf JSON 编码，并输出未赋值字段。
- protobuf 的 `int64` 字段在 JSON 中编码为字符串，例如 `"sequence": "12"`。
- protobuf 时间戳使用 RFC 3339 字符串，例如 `"2026-07-31T08:30:00Z"`。
- 接口 5 的响应是 Go 包装结构，使用标准 JSON 编码，内部零值字段可能被省略。

### 失败响应

失败响应格式：

```json
{
  "code": 400,
  "message": "请求参数解析失败"
}
```

| HTTP 状态码 | 说明 |
|---|---|
| 400 | 请求体解析失败或参数校验失败 |
| 401 | 缺少或使用了无效的访问凭证 |
| 403 | 无权访问租户或资源 |
| 404 | 下游资源不存在 |
| 450 | 下游自定义业务错误；具体业务码见响应体 `code` |
| 500 | 服务内部错误 |
| 503 | IAM 服务标识未配置或依赖服务不可用 |

> BFF 对 Kratos 标准错误只输出数值 `code` 和 `message`，内部 reason（如 `MOBILE_REQUIRED`）不会出现在 HTTP 响应体中。下文错误表因此以 HTTP 状态码、触发条件和实际消息为主。

### CORS

- 允许的方法：`GET`、`POST`、`HEAD`、`PUT`、`PATCH`、`DELETE`。
- 允许携带凭证。
- Origin 必须包含 `camera360.com`。
- 当前 CORS 允许头包含 `Content-Type`、`Authorization` 等；如浏览器需要主动发送 `X-Request-Id`，需确认网关或服务端 CORS 配置已放行该 Header。

## 公共数据结构

### 登录与 Bearer 鉴权

`/v1/account/login/verify-code` 会在服务端一次性完成以下操作：

1. 校验手机验证码并取得 usercenter-svc Token。
2. IAM 再次校验该 Token 与 `userId` 的绑定，并签发 IAM 会话。
3. IAM 校验租户成员关系，生成 `tenantSelection`。
4. IAM 解析 `actorChain` 和组织范围，生成 `requestedScope`。
5. BFF 将可信会话信息包装为 `loginContext.authorization.accessToken`。

前端不应自行构造 `userToken`、`userId`、`tenantId` 或 `permission` Header，也不需要在业务请求体重复提交 `permission`。后续接口统一发送：

```http
Authorization: Bearer <loginContext.authorization.accessToken>
```

BFF 会从该 Bearer 凭证恢复 IAM 会话、主体链和租户选择，再由 IAM 实时解析可信组织范围并鉴权。只有权限结果为 `allowed` 或 `masked`、有效范围合法且授权未过期时，BFF 才调用智能影楼服务。

各接口使用的权限标识：

| 接口 | resource | action |
|---|---|---|
| 查询会话列表 | `conversations` | `list` |
| 查询会话详情 | `conversations` | `get` |
| 查询历史消息 | `conversationRecords` | `list` |
| 发送消息 | `conversationRecords` | `send` |

> 获取上传凭证接口（接口 10）**不参与上表权限鉴权**，也不校验登录态。BFF 直接透传调用，不向 IAM 做资源级预鉴权。

### 分页结构 `Pagination`

| 字段 | 类型 | 说明 |
|---|---|---|
| `page` | int32 | 当前页码 |
| `pageSize` | int32 | 每页数量 |
| `count` | int32 | 数据总数 |
| `totalPage` | int32 | 总页数 |

### 租户结构 `LoginTenant`

| 字段 | 类型 | 说明 |
|---|---|---|
| `id` | string | 租户 ID |
| `name` | string | 租户名称 |

### 登录用户结构 `LoginUser`

| 字段 | 类型 | 说明 |
|---|---|---|
| `userId` | string | 用户 ID |
| `email` | string | 邮箱 |
| `cc` | int32 | 手机国家/地区码 |
| `mobile` | string | 手机号 |
| `forgetPass` | int32 | 忘记密码标记 |
| `setPass` | int32 | 是否已设置密码 |
| `avatar` | string | 头像 |
| `backgroundPic` | string | 背景图 |
| `lastLoginTime` | int64 | 最近登录时间 |
| `regDateTime` | int64 | 注册时间 |
| `nickname` | string | 昵称 |
| `desc` | string | 用户描述 |
| `gender` | int32 | 性别编码 |
| `language` | string | 语言 |
| `third` | map<string, ThirdInfo> | 第三方账号信息 |
| `firstLogin` | bool | 是否首次登录 |

`ThirdInfo`：

| 字段 | 类型 | 说明 |
|---|---|---|
| `id` | string | 第三方账号 ID |
| `nickname` | string | 第三方昵称 |
| `avatar` | string | 第三方头像 |
| `addTime` | int64 | 绑定时间 |
| `accessToken` | string | 不对前端返回，始终清空 |

> usercenter-svc 的 `token`、`tokenExpire`、`tokenEnd` 以及 `third.*.accessToken` 会在 BFF 返回前清除。手机号、邮箱和 Bearer Token 仍不得写入普通业务日志。

### 会话参与方 `ConversationParticipantEntity`

| 字段 | 类型 | 说明 |
|---|---|---|
| `principalId` | string | 参与方主体 ID |
| `principalType` | string | `unspecified`、`user`、`system`、`workload` |
| `displayName` | string | 显示名称 |
| `avatarRef` | string | 头像对象引用，可能受字段权限控制 |

### 会话最新记录摘要 `ConversationLastRecordEntity`

| 字段 | 类型 | 说明 |
|---|---|---|
| `recordId` | string | 记录 ID |
| `sequence` | int64/string | 会话内递增序号；protobuf JSON 中为字符串 |
| `recordType` | string | `unspecified`、`message`、`system`、`status` |
| `senderType` | string | `unspecified`、`user`、`agent`、`system` |
| `senderId` | string | 发送者主体 ID |
| `preview` | string | 消息内容摘要 |
| `createdAt` | Timestamp/string | 创建时间，RFC 3339 |

### 会话 `ConversationEntity`

| 字段 | 类型 | 说明 |
|---|---|---|
| `id` | string | 会话 ID，当前为 24 位十六进制 MongoDB ObjectID |
| `title` | string | 会话标题 |
| `status` | string | `unspecified`、`active`、`archived` |
| `participants` | ConversationParticipantEntity[] | 会话参与方 |
| `lastRecord` | ConversationLastRecordEntity/null | 最新记录摘要 |
| `unreadCount` | int64/string | 当前访问主体的未读数；protobuf JSON 中为字符串 |
| `createdAt` | Timestamp/string | 创建时间，RFC 3339 |
| `updatedAt` | Timestamp/string | 更新时间，RFC 3339 |
| `agentId` | string | 处理该会话的智能体标识 |

### 会话附件 `ConversationAttachmentEntity`

| 字段 | 类型 | 发送时是否必填 | 说明 |
|---|---|---|---|
| `attachmentId` | string | 是 | 附件 ID |
| `name` | string | 是 | 附件名称 |
| `mimeType` | string | 是 | MIME 类型 |
| `size` | int64/number | 是 | 字节数，必须大于等于 0；发送请求时使用 JSON 数值 |
| `objectRef` | string | 是 | 对象存储引用，可能受字段权限控制 |

### 消息内容 `ConversationRecordContentEntity`

| 字段 | 类型 | 是否必填 | 说明 |
|---|---|---|---|
| `contentType` | string | 是 | `text`、`image`、`file`、`mixed` |
| `text` | string | 条件必填 | 最多 10,000 个 Unicode 字符；`text` 类型必须非空 |
| `attachments` | ConversationAttachmentEntity[] | 条件必填 | 最多 20 项；`image`、`file` 类型必须至少 1 项 |

内容组合规则：

- `text`：`text` 去除空格后不能为空。
- `image` / `file`：`attachments` 不能为空。
- `mixed`：`text` 和 `attachments` 至少有一项非空。
- 每个附件的 `attachmentId`、`name`、`mimeType`、`objectRef` 去除空格后均不能为空。

### 会话记录 `ConversationRecordEntity`

| 字段 | 类型 | 说明 |
|---|---|---|
| `id` | string | 记录 ID |
| `conversationId` | string | 所属会话 ID |
| `sequence` | int64/string | 会话内递增序号；protobuf JSON 中为字符串 |
| `recordType` | string | `unspecified`、`message`、`system`、`status` |
| `senderType` | string | `unspecified`、`user`、`agent`、`system` |
| `senderId` | string | 发送者主体 ID |
| `senderDisplayName` | string | 发送者显示名称 |
| `content` | ConversationRecordContentEntity/null | 消息内容 |
| `createdAt` | Timestamp/string | 创建时间，RFC 3339 |

---

## 0. 服务健康检查

**GET** `/ping`

说明：用于负载均衡或容器探针检查 HTTP Server 是否可响应。该接口不进入业务 trace。

请求示例：

```bash
curl -i '{BASE_URL}/ping'
```

成功响应：

```http
HTTP/1.1 204 No Content
```

---

## 1. 示例 GET 接口

**GET** `/v1/example/`

说明：模板工程保留的调试/示例接口，不属于智能影楼业务接口。路径末尾的 `/` 是注册路由的一部分。

请求示例：

```bash
curl '{BASE_URL}/v1/example/'
```

成功响应：

```json
["example", "get"]
```

---

## 2. 示例 POST 接口

**POST** `/v1/example/`

说明：模板工程保留的 JSON 绑定和错误返回示例。路径末尾的 `/` 是注册路由的一部分。

请求参数：

| 参数名 | 类型 | 是否必填 | 说明 |
|---|---|---|---|
| `name` | string | 否 | 原样返回；传 `error` 时主动返回 400 |

请求示例：

```bash
curl -X POST '{BASE_URL}/v1/example/' \
  -H 'Content-Type: application/json' \
  -d '{"name":"demo"}'
```

成功响应：

```json
"demo"
```

错误：

| HTTP 状态码 | 触发条件 | message |
|---|---|---|
| 400 | `name == "error"` | `response message` |

---

## 3. 发送手机登录验证码

**POST** `/v1/account/mobile/verify-code/send`

说明：通过 usercenter-svc 向指定手机号发送登录或重新发送登录验证码。

请求参数：

| 参数名 | 类型 | 是否必填 | 默认值 | 说明 |
|---|---|---|---|---|
| `mobile` | string | 是 | - | 手机号，去除首尾空格后不能为空 |
| `cc` | string | 否 | `"86"` | 国家/地区码，必须是 int32 范围内的正整数字符串 |
| `type` | string | 否 | `"login"` | `login` 或 `login_resend` |
| `isVoice` | string | 否 | `"0"` | 是否发送语音验证码：`"0"` 否，`"1"` 是 |

请求示例：

```bash
curl -X POST '{BASE_URL}/v1/account/mobile/verify-code/send' \
  -H 'Content-Type: application/json' \
  -d '{
    "mobile": "13800138000",
    "cc": "86",
    "type": "login",
    "isVoice": "0"
  }'
```

成功响应：

```json
{}
```

错误：

| HTTP 状态码 | 触发条件 | message |
|---|---|---|
| 400 | `mobile` 为空 | `mobile 不能为空` |
| 400 | `cc` 不是正整数或超出 int32 | `cc 必须为正整数` |
| 400 | `isVoice` 不是非负整数 | `isVoice 必须为非负整数` |
| 400 | `isVoice` 不是 0 或 1 | `isVoice 只能为 0 或 1` |
| 400 | `type` 不在允许范围 | `type 只能为 login 或 login_resend` |
| 450/5xx | usercenter-svc 返回业务错误或服务错误 | 透传下游消息 |

---

## 4. 查询手机号可登录的租户

**GET** `/v1/account/login/tenants`

说明：先按手机号从 usercenter-svc 查询用户，再从 IAM 查询该用户可登录的租户。该接口固定使用国家/地区码 `86`。

Query 参数：

| 参数名 | 类型 | 是否必填 | 说明 |
|---|---|---|---|
| `mobile` | string | 是 | 手机号，去除首尾空格后不能为空 |

请求示例：

```bash
curl --get '{BASE_URL}/v1/account/login/tenants' \
  --data-urlencode 'mobile=13800138000'
```

成功响应：

```json
{
  "tenants": [
    {
      "id": "tenant_001",
      "name": "示例影楼"
    }
  ]
}
```

返回字段：

| 字段 | 类型 | 说明 |
|---|---|---|
| `tenants` | LoginTenant[] | 可登录租户列表；无数据时为 `[]` |

错误：

| HTTP 状态码 | 触发条件 | message |
|---|---|---|
| 400 | `mobile` 为空 | `mobile 不能为空` |
| 401 | usercenter-svc 返回的用户 ID 为空 | `登录用户信息无效` |
| 450/5xx | usercenter-svc 或 IAM 返回业务错误或服务错误 | 透传下游消息 |

---

## 5. 手机验证码登录并选择租户

**POST** `/v1/account/login/verify-code`

说明：使用手机验证码登录 usercenter-svc，并由 IAM 校验 usercenter Token、建立 IAM 会话、选择租户和解析可信权限范围。接口以一个 `loginContext` 聚合返回用户、租户、Authorization 和 permission。

请求参数：

| 参数名 | 类型 | 是否必填 | 默认值 | 说明 |
|---|---|---|---|---|
| `mobile` | string | 是 | - | 手机号 |
| `cc` | string | 否 | `"86"` | 国家/地区码，必须是 int32 范围内的正整数字符串 |
| `verifyCode` | string | 是 | - | 手机验证码 |
| `tenantID` | string | 是 | - | 目标租户 ID；字段名中的 `ID` 为大写 |

请求示例：

```bash
curl -X POST '{BASE_URL}/v1/account/login/verify-code' \
  -H 'Content-Type: application/json' \
  -H 'X-Client-Fingerprint: browser-device-001' \
  -d '{
    "mobile": "13800138000",
    "cc": "86",
    "verifyCode": "123456",
    "tenantID": "tenant_001"
  }'
```

成功响应示例：

```json
{
  "loginContext": {
    "user": {
      "userId": "user_001",
      "cc": 86,
      "mobile": "13800138000",
      "nickname": "示例用户",
      "firstLogin": false
    },
    "tenant": {
      "id": "tenant_001",
      "name": "示例影楼"
    },
    "authorization": {
      "tokenType": "Bearer",
      "accessToken": "<bff-access-token>",
      "expiresAt": "2026-07-31T09:00:00Z"
    },
    "permission": {
      "actorChain": {
        "initiatorPrincipalId": "principal_user_001",
        "effectivePrincipalId": "principal_user_001",
        "delegationIds": []
      },
      "tenantSelection": {
        "tenantId": "tenant_001",
        "source": "session",
        "proofRef": "<opaque-proof>"
      },
      "requestedScope": {
        "scopeType": "store",
        "scopeIds": ["store_001"]
      }
    }
  }
}
```

返回字段：

| 字段 | 类型 | 说明 |
|---|---|---|
| `loginContext` | LoginContext | 聚合登录上下文 |
| `loginContext.user` | LoginUser | 已登录用户；不包含 usercenter Token |
| `loginContext.tenant` | LoginTenant | 已选择并完成成员关系校验的租户 |
| `loginContext.authorization.tokenType` | string | 固定为 `Bearer` |
| `loginContext.authorization.accessToken` | string | 后续业务接口 `Authorization` Header 使用的唯一 Token |
| `loginContext.authorization.expiresAt` | Timestamp/string | Token 到期时间，取 IAM accessToken 与租户选择凭证的较早到期时间 |
| `loginContext.permission.actorChain` | object | IAM 确认的发起主体和生效主体 |
| `loginContext.permission.tenantSelection` | object | IAM 签发的租户选择及不透明证明 |
| `loginContext.permission.requestedScope` | object | IAM 根据角色和组织树计算出的可信组织范围 |

> `permission` 用于前端展示和诊断，不应被修改，也不需要在后续请求中回传。后续请求只使用 `loginContext.authorization.accessToken`。

错误：

| HTTP 状态码 | 触发条件 | message |
|---|---|---|
| 400 | `mobile` 为空 | `mobile 不能为空` |
| 400 | `verifyCode` 为空 | `verifyCode 不能为空` |
| 400 | `tenantID` 为空 | `tenantID 不能为空` |
| 400 | `cc` 不是正整数或超出 int32 | `cc 必须为正整数` |
| 401 | 登录用户 ID 无效 | `登录用户信息无效` |
| 401 | usercenter Token 无效，或 IAM 未返回可信主体/上下文 | `authentication failed` 或对应 IAM 错误 |
| 403 | 用户的可登录租户列表中不存在 `tenantID` | `无权访问该租户` |
| 503 | BFF 未配置 IAM 服务标识 | `IAM 服务标识未配置` |
| 450/5xx | usercenter-svc 或 IAM 返回业务错误或服务错误 | 透传下游消息 |

> BFF 调用 IAM 时仅携带 `params.iamServiceID` 对应的 `x-pg-service-id`，该标识只用于调用方
> 识别、审计和限流，不使用 secret、不创建服务会话，也不查询 workload 数据。用户 Token、
> 租户成员关系和权限仍由 IAM 校验，前端不需要回传服务标识。

---

## 6. 查询会话列表

**POST** `/v1/conversations/list`

说明：查询当前租户、当前生效主体在指定组织范围内可见的会话列表。IAM 可能根据字段规则对响应进行脱敏。

权限标识：`conversations:list`

请求参数：

| 参数名 | 类型 | 是否必填 | 默认值 | 说明 |
|---|---|---|---|---|
| `page` | int32 | 否 | `1` | 从 1 开始；传 `0` 表示使用默认值；不能小于 0 |
| `pageSize` | int32 | 否 | `20` | 传 `0` 表示使用默认值，最大 100 |
| `status` | string | 否 | `active` | `""`、`unspecified`、`active`、`archived` |
| `agentId` | string | 是 | - | 待筛选的智能体标识，去除首尾空格后不能为空，最多 128 个 Unicode 字符 |

请求示例：

```bash
curl -X POST '{BASE_URL}/v1/conversations/list' \
  -H 'Authorization: Bearer <loginContext.authorization.accessToken>' \
  -H 'X-Request-Id: req-20260731-001' \
  -H 'Content-Type: application/json' \
  -d '{
    "page": 1,
    "pageSize": 20,
    "status": "active",
    "agentId": "agent_001"
  }'
```

成功响应示例：

```json
{
  "items": [
    {
      "id": "688b5fd843b48d40ac0c9f01",
      "title": "产品精修需求",
      "status": "active",
      "participants": [
        {
          "principalId": "principal_user_001",
          "principalType": "user",
          "displayName": "示例用户",
          "avatarRef": ""
        }
      ],
      "lastRecord": {
        "recordId": "688b60b943b48d40ac0c9f02",
        "sequence": "12",
        "recordType": "message",
        "senderType": "agent",
        "senderId": "agent_001",
        "preview": "已收到您的精修需求",
        "createdAt": "2026-07-31T08:30:00Z"
      },
      "unreadCount": "1",
      "createdAt": "2026-07-31T08:00:00Z",
      "updatedAt": "2026-07-31T08:30:00Z",
      "agentId": "agent_001"
    }
  ],
  "pagination": {
    "page": 1,
    "pageSize": 20,
    "count": 1,
    "totalPage": 1
  }
}
```

返回字段：

| 字段 | 类型 | 说明 |
|---|---|---|
| `items` | ConversationEntity[] | 当前页会话；无数据时为 `[]` |
| `pagination` | Pagination | 分页信息 |

接口特有错误：

| HTTP 状态码 | 触发条件 | message |
|---|---|---|
| 400 | `page < 0` | `page 不能小于 0` |
| 400 | `pageSize < 0` 或 `pageSize > 100` | `pageSize 必须在 0 到 100 之间` |
| 400 | `status` 不在允许范围 | `status 无效` |
| 400 | `agentId` 为空 | `agentId 不能为空` |
| 400 | `agentId` 超过 128 字符 | `agentId 不能超过 128 个字符` |

此外可能返回“会话接口通用错误”一节中的认证、权限和依赖错误。

---

## 7. 查询会话详情

**GET** `/v1/conversations/{conversationId}`

说明：通过会话 ID 查询当前租户、当前生效主体在指定组织范围内可见的会话详情。IAM 可能根据字段规则对响应进行脱敏。

权限标识：`conversations:get`

路径参数：

| 参数名 | 类型 | 是否必填 | 说明 |
|---|---|---|---|
| `conversationId` | string | 是 | 24 位十六进制 MongoDB ObjectID |

请求示例：

```bash
curl '{BASE_URL}/v1/conversations/688b5fd843b48d40ac0c9f01' \
  -H 'Authorization: Bearer <loginContext.authorization.accessToken>' \
  -H 'X-Request-Id: req-20260808-001'
```

成功响应示例：

```json
{
  "conversation": {
    "id": "688b5fd843b48d40ac0c9f01",
    "title": "产品精修需求",
    "status": "active",
    "participants": [
      {
        "principalId": "principal_user_001",
        "principalType": "user",
        "displayName": "示例用户",
        "avatarRef": ""
      }
    ],
    "lastRecord": {
      "recordId": "688b60b943b48d40ac0c9f02",
      "sequence": "12",
      "recordType": "message",
      "senderType": "agent",
      "senderId": "agent_001",
      "preview": "已收到您的精修需求",
      "createdAt": "2026-07-31T08:30:00Z"
    },
    "unreadCount": "1",
    "createdAt": "2026-07-31T08:00:00Z",
    "updatedAt": "2026-07-31T08:30:00Z",
    "agentId": "agent_001"
  }
}
```

返回字段：

| 字段 | 类型 | 说明 |
|---|---|---|
| `conversation` | ConversationEntity | 当前主体可见的会话详情 |

接口特有错误：

| HTTP 状态码 | 触发条件 | message |
|---|---|---|
| 400 | `conversationId` 为空 | `conversationId 不能为空` |
| 400 | `conversationId` 不是 24 位十六进制字符串 | `conversationId 无效` |
| 404 | 会话不存在或对当前主体不可见 | 下游通常返回 `conversation not found` |

此外可能返回“会话接口通用错误”一节中的认证、权限和依赖错误。

---

## 8. 查询会话历史消息

**POST** `/v1/conversations/messages/history`

说明：按游标查询指定会话中当前主体可见的历史记录。返回的 `items` 按时间正序排列。

权限标识：`conversationRecords:list`

请求参数：

| 参数名 | 类型 | 是否必填 | 默认值 | 说明 |
|---|---|---|---|---|
| `conversationId` | string | 是 | - | 24 位十六进制 MongoDB ObjectID |
| `beforeSequence` | int64 | 否 | `0` | 查询该序号之前的消息；`0` 表示从最新消息开始；不能小于 0 |
| `limit` | int32 | 否 | `50` | 单次最多返回数量；`0` 表示默认值，最大 100 |

请求示例：

```bash
curl -X POST '{BASE_URL}/v1/conversations/messages/history' \
  -H 'Authorization: Bearer <loginContext.authorization.accessToken>' \
  -H 'Content-Type: application/json' \
  -d '{
    "conversationId": "688b5fd843b48d40ac0c9f01",
    "beforeSequence": 0,
    "limit": 50
  }'
```

成功响应示例：

```json
{
  "items": [
    {
      "id": "688b60b943b48d40ac0c9f02",
      "conversationId": "688b5fd843b48d40ac0c9f01",
      "sequence": "12",
      "recordType": "message",
      "senderType": "user",
      "senderId": "principal_user_001",
      "senderDisplayName": "示例用户",
      "content": {
        "contentType": "text",
        "text": "请帮我处理这组照片",
        "attachments": []
      },
      "createdAt": "2026-07-31T08:30:00Z"
    }
  ],
  "nextBeforeSequence": "12",
  "hasMore": true
}
```

返回字段：

| 字段 | 类型 | 说明 |
|---|---|---|
| `items` | ConversationRecordEntity[] | 历史记录，按时间正序；无数据时为 `[]` |
| `nextBeforeSequence` | int64/string | 下一页请求应使用的 `beforeSequence` |
| `hasMore` | bool | 是否还有更早的记录 |

翻页示例：

```json
{
  "conversationId": "688b5fd843b48d40ac0c9f01",
  "beforeSequence": 12,
  "limit": 50
}
```

接口特有错误：

| HTTP 状态码 | 触发条件 | message |
|---|---|---|
| 400 | `conversationId` 为空 | `conversationId 不能为空` |
| 400 | `conversationId` 不是 24 位十六进制字符串 | `conversationId 无效` |
| 400 | `beforeSequence < 0` | `beforeSequence 不能小于 0` |
| 400 | `limit < 0` 或 `limit > 100` | `limit 必须在 0 到 100 之间` |
| 404 | 会话不存在或对当前主体不可见 | 下游通常返回 `conversation not found` |

此外可能返回“会话接口通用错误”一节中的认证、权限和依赖错误。

---

## 9. 发送消息

**POST** `/v1/conversations/messages/send`

说明：传入 `conversationId` 时向已有会话追加消息；不传或传空字符串时创建新会话并写入首条消息。新会话标题由服务端根据首条消息生成。

- `idempotencyKey` 用于保证客户端重试不会重复写入消息。
- IAM 可能根据字段规则对响应中的对象引用等字段进行脱敏。

权限标识：`conversationRecords:send`

请求参数：

| 参数名 | 类型 | 是否必填 | 说明 |
|---|---|---|---|
| `conversationId` | string | 否 | 目标会话 ID，非空时必须是 24 位十六进制字符串；为空时创建新会话 |
| `content` | ConversationRecordContentEntity | 是 | 消息内容 |
| `idempotencyKey` | string | 是 | 去除空格后不能为空，最多 128 个 Unicode 字符 |
| `agentId` | string | 是 | 处理该会话的智能体标识，去除首尾空格后不能为空，最多 128 个 Unicode 字符 |

创建文本会话请求示例：

```bash
curl -X POST '{BASE_URL}/v1/conversations/messages/send' \
  -H 'Authorization: Bearer <loginContext.authorization.accessToken>' \
  -H 'Content-Type: application/json' \
  -d '{
    "content": {
      "contentType": "text",
      "text": "请帮我处理这组照片",
      "attachments": []
    },
    "idempotencyKey": "msg-20260731-0001",
    "agentId": "agent_001"
  }'
```

向已有会话发送带附件消息请求示例：

```json
{
  "conversationId": "688b5fd843b48d40ac0c9f01",
  "content": {
    "contentType": "mixed",
    "text": "原图在附件中",
    "attachments": [
      {
        "attachmentId": "attachment_001",
        "name": "photo.jpg",
        "mimeType": "image/jpeg",
        "size": 1024000,
        "objectRef": "oss://bucket/path/photo.jpg"
      }
    ]
  },
  "idempotencyKey": "msg-20260731-0002",
  "agentId": "agent_001"
}
```

新会话标题规则：

- 正文非空时，使用折叠空白后的正文前 20 个 Unicode 字符。
- 正文为空时，默认标题为 `新会话`。

成功响应示例：

```json
{
  "conversation": {
    "id": "688b5fd843b48d40ac0c9f01",
    "title": "产品精修需求",
    "status": "active",
    "participants": [
      {
        "principalId": "principal_user_001",
        "principalType": "user",
        "displayName": "示例用户",
        "avatarRef": ""
      }
    ],
    "lastRecord": {
      "recordId": "688b60b943b48d40ac0c9f02",
      "sequence": "1",
      "recordType": "message",
      "senderType": "user",
      "senderId": "principal_user_001",
      "preview": "请帮我处理这组照片",
      "createdAt": "2026-07-31T08:30:00Z"
    },
    "unreadCount": "0",
    "createdAt": "2026-07-31T08:30:00Z",
    "updatedAt": "2026-07-31T08:30:00Z",
    "agentId": "agent_001"
  },
  "record": {
    "id": "688b60b943b48d40ac0c9f02",
    "conversationId": "688b5fd843b48d40ac0c9f01",
    "sequence": "1",
    "recordType": "message",
    "senderType": "user",
    "senderId": "principal_user_001",
    "senderDisplayName": "示例用户",
    "content": {
      "contentType": "text",
      "text": "请帮我处理这组照片",
      "attachments": []
    },
    "createdAt": "2026-07-31T08:30:00Z"
  }
}
```

返回字段：

| 字段 | 类型 | 说明 |
|---|---|---|
| `conversation` | ConversationEntity | 追加消息的已有会话，或本次创建的新会话 |
| `record` | ConversationRecordEntity | 本次写入或由幂等键命中的消息记录 |

接口特有错误：

| HTTP 状态码 | 触发条件 | message |
|---|---|---|
| 400 | `conversationId` 非空且不是 24 位十六进制字符串 | `conversationId 无效` |
| 400 | `content` 缺失 | `content 不能为空` |
| 400 | `agentId` 为空 | `agentId 不能为空` |
| 400 | `agentId` 超过 128 字符 | `agentId 不能超过 128 个字符` |
| 400 | `idempotencyKey` 为空 | `idempotencyKey 不能为空` |
| 400 | `idempotencyKey` 超过 128 字符 | `idempotencyKey must not exceed 128 characters` |
| 400 | `contentType` 非法 | `invalid content.contentType` |
| 400 | `text` 超过 10,000 字符 | `content.text must not exceed 10000 characters` |
| 400 | 附件超过 20 个 | `content.attachments must not exceed 20 items` |
| 400 | `text` 类型的正文为空 | `content.text is required for text messages` |
| 400 | `image` / `file` 类型没有附件 | `content.attachments is required for attachment messages` |
| 400 | `mixed` 类型的正文和附件都为空 | `message content must not be empty` |
| 400 | 附件必填字段为空 | `attachmentId, name, mimeType and objectRef are required` |
| 400 | 附件 `size < 0` | `attachment.size must not be negative` |
| 404 | `conversationId` 对应会话不存在或对当前主体不可见 | 下游通常返回 `conversation not found` |

此外可能返回“会话接口通用错误”一节中的认证、权限和依赖错误。

### 幂等行为

同一访问上下文中重复提交相同 `idempotencyKey` 时，下游服务应返回首次写入的会话和消息记录，而不是创建或追加重复消息。客户端重试时必须复用原幂等键，并保持 `conversationId` 不变。

---

## 10. 获取 OSS 上传凭证

**POST** `/v1/conversations/upload-credential`

说明：在**上传文件到 OSS 之前**调用，获取一份短期有效的上传凭证。该接口不校验登录态、不进行 IAM 资源级鉴权；若客户端携带 `Authorization` 头，BFF 会原样转发给下游，但不做任何校验。拿到凭证后，前端按凭证类型把文件上传到 OSS，再把返回的 `uri` 作为消息附件中的 `objectRef` 传给发送消息接口。

请求参数：

| 参数名 | 类型 | 是否必填 | 说明 |
|---|---|---|---|
| `uploadType` | string | 是 | 上传分类，仅作对象 key 前缀，不校验白名单；去除首尾空格后不能为空 |
| `credentialType` | int32 | 是 | 凭证类型，见下表；不能为 `0` |
| `fileName` | string | 否 | 文件名，用于提取扩展名 |
| `etag` | string | 是 | 文件唯一标识（如 MD5），去除首尾空格后不能为空；用作对象 key 的一部分 |
| `fileSize` | int64/number | 否 | 文件大小（字节）；不能小于 0 |
| `contentType` | string | 否 | 文件 MIME 类型，例如 `image/jpeg`；仅 `credentialType = 3`（预签名 PUT）用于生成签名 |

`credentialType` 取值：

| 值 | 名称 | 说明 |
|---|---|---|
| `1` | `UPLOAD_CREDENTIAL_TYPE_POST_FORM` | 阿里云 PostForm 表单上传 |
| `2` | `UPLOAD_CREDENTIAL_TYPE_STS` | 阿里云 STS 临时凭证 |
| `3` | `UPLOAD_CREDENTIAL_TYPE_PRESIGNED_URL` | 预签名 PUT 地址 |

> BFF 请求结构 `fileSize`、`credentialType` 使用 Go 原生数值绑定，请求体中请以 JSON 数值提交（如 `"credentialType": 1`、`"fileSize": 1024`），不要传字符串。

请求示例（PostForm）：

```bash
curl -X POST '{BASE_URL}/v1/conversations/upload-credential' \
  -H 'Authorization: Bearer <loginContext.authorization.accessToken>' \
  -H 'Content-Type: application/json' \
  -d '{
    "uploadType": "conversation-image",
    "credentialType": 1,
    "fileName": "photo.jpg",
    "etag": "etag-001",
    "fileSize": 1024000,
    "contentType": "image/jpeg"
  }'
```

成功响应示例（PostForm）：

```json
{
  "uri": "conversation-image/2026/08/photo.jpg",
  "postForm": {
    "uploadToken": "<upload-token-json>",
    "upHost": "https://oss-cn-hangzhou.aliyuncs.com",
    "expireAt": "1780000000"
  }
}
```

成功响应示例（STS）：

```json
{
  "uri": "conversation-image/2026/08/photo.jpg",
  "sts": {
    "uploadToken": "<sts-token-json>",
    "upHost": "https://oss-cn-hangzhou.aliyuncs.com",
    "innerDomain": "https://oss-cn-hangzhou-internal.aliyuncs.com",
    "expireAt": "1780000000"
  }
}
```

成功响应示例（预签名 PUT）：

```json
{
  "uri": "conversation-image/2026/08/photo.jpg",
  "presignedUrl": {
    "preSignedURL": "https://bucket.oss-cn-hangzhou.aliyuncs.com/...?...",
    "method": "PUT",
    "headers": {
      "Content-Type": "image/jpeg"
    }
  }
}
```

返回字段：

| 字段 | 类型 | 说明 |
|---|---|---|
| `uri` | string | 上传完成后用于引用该文件的 URI；应作为发送消息附件中的 `objectRef` |
| `postForm` | PostFormCredential/null | PostForm 表单上传凭证 |
| `sts` | StsCredential/null | STS 临时凭证 |
| `presignedUrl` | PresignedURLCredential/null | 预签名 PUT 地址 |

`postForm` / `sts` / `presignedUrl` 三者只出现其一（oneof）。各子结构字段：

`PostFormCredential`：

| 字段 | 类型 | 说明 |
|---|---|---|
| `uploadToken` | string | 表单上传凭证（JSON，含 accessKeyId/signature/policy/key/host） |
| `upHost` | string | 上传主机 |
| `expireAt` | int64/string | 过期时间（秒级 Unix 时间戳） |

`StsCredential`：

| 字段 | 类型 | 说明 |
|---|---|---|
| `uploadToken` | string | STS 临时凭证（JSON，含 accessKeyId/accessKeySecret/securityToken/expiration） |
| `upHost` | string | 公网上传主机 |
| `innerDomain` | string | 内网访问域名 |
| `expireAt` | int64/string | 过期时间（秒级 Unix 时间戳） |

`PresignedURLCredential`：

| 字段 | 类型 | 说明 |
|---|---|---|
| `preSignedURL` | string | 预签名 PUT 地址 |
| `method` | string | 请求方法（`PUT`） |
| `headers` | map<string,string> | 上传需携带的请求头；非空时必须带上 |

> 响应为 protobuf 消息，`expireAt` 等 `int64` 字段在 JSON 中编码为字符串，前端请按字符串处理。

接口特有错误：

| HTTP 状态码 | 触发条件 | message |
|---|---|---|
| 400 | 请求体缺失 | `请求不能为空` |
| 400 | `uploadType` 为空 | `uploadType 不能为空` |
| 400 | `etag` 为空 | `etag 不能为空` |
| 400 | `credentialType` 不是 `1`/`2`/`3` | `credentialType 无效` |
| 400 | `fileSize < 0` | `fileSize 不能小于 0` |
| 450/5xx | 下游获取凭证失败 | 透传下游错误消息 |

> 该接口不校验 Bearer Token，因此不返回 401 鉴权错误，也不执行 IAM 预鉴权。请求体缺失或参数非法时仍返回 400。

### 前端接入流程（推荐）

1. 用户选择待上传文件后，计算文件唯一标识（如 MD5）作为 `etag`，并携带文件信息调用本接口获取凭证。
2. 根据返回的 `postForm` / `sts` / `presignedUrl` 类型执行对应上传：
   - `postForm`：按 `uploadToken` 中的字段与 `upHost` 构造 multipart/form-data 表单上传。
   - `sts`：使用 `uploadToken` 中的临时密钥初始化 OSS SDK，向 `upHost` 上传。
   - `presignedUrl`：按 `method` 与 `headers` 对 `preSignedURL` 发起 PUT 上传；请求的 `Content-Type` 必须与获取凭证时传入的 `contentType` 一致。
3. 上传成功后，将响应中的 `uri` 填入发送消息接口的附件 `objectRef`，并同时填写 `attachmentId`、`name`、`mimeType`、`size`。
4. 凭证有有效期，建议在每次上传前重新获取，避免复用已过期凭证。

---

## 会话接口通用错误

### 请求体和 Bearer Token

| HTTP 状态码 | 触发条件 | message |
|---|---|---|
| 400 | JSON 无法解析或类型不匹配 | `请求参数解析失败` |
| 401 | 未传 `Authorization`、格式不是 Bearer、或 Token 为空 | `缺少有效的 Bearer 访问令牌` |
| 401 | Bearer Token 无法解码、字段缺失或已损坏 | `Bearer 访问令牌无效或已损坏` |

### IAM 与服务错误

| HTTP 状态码 | 触发条件 | message |
|---|---|---|
| 401 | IAM 未返回可信访问上下文 | `IAM 未返回可信访问上下文` |
| 403 | IAM 决策不是 `allowed`/`masked`，范围无效或决策已过期 | 按接口分别为 `无权查询会话列表`、`无权查询会话详情`、`无权查询会话历史消息`、`无权发送会话消息` |
| 500 | 权限请求或决策无法序列化 | `权限上下文序列化失败` |
| 503 | 服务端未配置 IAM 服务标识 | `IAM 服务标识未配置` |
| 450/5xx | IAM、usercenter-svc 或 smart-photo-studio-svc 返回其他错误 | 透传下游错误消息 |

## 接入注意事项

1. 生产业务不要依赖 `/v1/example/`，它是模板示例路由。
2. 会话 ID 必须是 24 位十六进制字符串。
3. 会话接口只发送登录响应中的 Bearer Token；不要增加 `userToken`、`userId`、`tenantId`、`permission` Header，也不要在请求体重复传权限结构。
4. 历史消息使用 `nextBeforeSequence` 游标向前翻页，不要将它当成页码。
5. 发送消息重试时复用 `idempotencyKey`。
6. 查询会话列表、创建会话和向已有会话发送消息时必须传入同一个业务场景对应的 `agentId`。
7. 前端解析 protobuf 响应时，应将 `sequence`、`unreadCount`、`nextBeforeSequence`、`expireAt` 等 `int64` 字段按字符串处理，避免 JavaScript 精度丢失。
8. `loginContext.authorization.accessToken`、手机号、附件对象引用以及上传凭证中的 `uploadToken`/`preSignedURL` 属于敏感信息，日志和埋点必须脱敏。
9. 上传凭证接口不校验登录态与资源权限，任何能访问该地址的客户端都可调用；若需限流或鉴权，应另行评估。
