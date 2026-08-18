# OA Cookie V2 扫码登录新增接口计划

## 状态

已实施，待 UI 联调。

## 背景

现有短信验证码登录通过 `POST /v1/account/login/verify-code` 完成，成功响应中的
`loginContext` 包含以下四部分：

- `user`：UserCenter 用户信息，返回前清除 UserCenter Token 等敏感字段。
- `tenant`：当前选中的 IAM 租户（门店）。
- `authorization`：供后续业务接口使用的 Bearer 认证信息。
- `permission`：IAM 确认的主体、租户选择和组织权限范围。

现有 `GET /v2/auth/session` 已完成 OA Cookie 校验，并返回 OA 用户的 `id`、
`name` 和 `email`。该接口已经与 UI 联调成功，本次保持路径、Cookie 校验和会话
检查职责不变，但在成功响应的 `user` 中新增 `mobile`，供 UI 查询门店。

本次新增独立的 `POST /v2/login/verify-session`，在 OA Cookie 已验证的前提下，
使用服务端配置表按 OA 邮箱查询手机号，取得 UserCenter 用户和 Token，复用现有
IAM 登录逻辑，返回
与短信验证码登录一致的完整 `loginContext`。

## 本次目标

1. 扩展 `GET /v2/auth/session` 成功响应，在 OA 用户信息中新增 `mobile`。
2. 新增 `POST /v2/login/verify-session`，作为 OA 扫码后的应用登录接口。
3. 新接口必须独立校验 OA Cookie，不能依赖 UI 之前调用 session 的结果。
4. 因当前尚无“根据邮箱查询手机号”接口，新增服务端配置表模拟该服务，使用经过
   验证的 OA 邮箱查询手机号，国家区号暂时固定为 `86`。
5. 使用配置表查到的手机号查询 UserCenter 用户及建立 IAM 登录所需的 Token。
6. UI 只提交选中的 `tenantID`；服务端重新验证该用户确实属于该租户。
7. 复用短信登录已有的 IAM 认证、租户选择和权限上下文生成逻辑。
8. 成功时返回 `user`、`tenant`、`authorization`、`permission` 四部分。
9. 保持全部 `/v1` 路由及短信验证码登录行为不变。

## 非目标

- 本次不改变 `GET /v2/auth/session` 的 Cookie 校验和错误响应；只新增成功响应的
  `user.mobile` 字段。
- 本次不接入外部“根据 OA 邮箱查询手机号”服务，仅用配置表模拟其查询契约。
- 本次不发送或校验短信验证码。
- 本次不允许 `/v1/account/login/verify-code` 跳过短信验证码。
- 本次不修改 `/v1/account/mobile/verify-code/send`、
  `/v1/account/login/tenants` 和 `/v1/account/login/verify-code` 的接口契约。
- 本次不修改 `/v2/auth/logout` 的 Cookie 清理行为。
- 本次不把 OA Cookie、OA Token、UserCenter Token 或 IAM Token 写入日志。
- 本次配置表只用于受控联调，不替代正式的 OA 邮箱与手机号身份绑定服务。

## 接口分工

| 方法 | 路径 | 认证 | 职责 | 本次处理 |
|---|---|---|---|---|
| GET | `/v2/auth/session` | OA Cookie | 检查 OA 登录状态，返回 OA 用户及手机号 | 扩展成功响应 |
| GET | `/v1/account/login/tenants?mobile=...` | 无 | 根据手机号查询可登录门店 | 暂时复用 |
| POST | `/v2/login/verify-session` | OA Cookie | 使用 OA 会话建立完整应用登录上下文 | 新增 |
| POST | `/v1/account/login/verify-code` | 手机验证码 | 原短信验证码登录 | 保持不变 |
| POST | `/v2/auth/logout` | 无强制认证 | 清理 OA Cookie | 保持不变 |

## UI 调用流程

```text
UI 点击二维码登录
  -> 跳转 OA 登录页面
  -> OA 扫码验证成功
  -> OA 响应设置 Cookie，浏览器自动保存
  -> UI 调用 GET /v2/auth/session
      -> 成功：确认 OA Cookie 当前有效并取得 OA 用户和 mobile
      -> 401：返回 OA 登录流程
  -> UI 使用 session 返回的 mobile 调用 GET /v1/account/login/tenants?mobile=...
      -> 显示该手机号用户可登录的门店列表
  -> 用户选择一个门店
  -> UI 调用 POST /v2/login/verify-session
      -> Body 只传 tenantID
      -> 浏览器自动携带 OA Cookie
  -> BFF 再次验证 OA Cookie
  -> BFF 使用已验证 OA 邮箱从配置表取得手机号
  -> BFF 使用该手机号建立 UserCenter 与 IAM 登录上下文
  -> BFF 返回 loginContext
  -> UI 保存 authorization，并进入业务页面
```

`GET /v2/auth/session` 和 `POST /v2/login/verify-session` 是两个独立请求。即使前者
刚刚成功，后者仍必须重新校验 Cookie，因为服务端不能信任 UI 声称的前一次调用
结果，Cookie 也可能在两个请求之间过期或被清理。

Cookie 应由 OA 通过 `Set-Cookie` 设置，并由浏览器按域名规则自动携带。UI 不读取、
不解析，也不手工注入 HttpOnly Cookie。

## 扩展 session 接口

### 请求

```http
GET /v2/auth/session
Cookie: c360_oa_user_info=<浏览器自动携带>
```

### 成功响应

```json
{
  "user": {
    "id": "oa@example.com",
    "name": "OA 用户",
    "email": "xuying@camera360.com",
    "mobile": "18008008005"
  }
}
```

`id` 和 `email` 继续来自经过验证的 OA Cookie，`name` 来自 OA 用户信息。
`mobile` 当前由服务端使用经过验证的 `email` 查询配置表，UI 不传入也不能覆盖：

```text
OA Cookie 中经过验证的 email
  -> 配置表模拟的邮箱手机号映射服务
  -> session 返回映射 mobile
```

该接口仍然不查询门店、不调用 IAM 登录、不签发新的 BFF Bearer 凭证。邮箱没有
配置映射时返回 `403`，不能伪装成 Cookie 失效。后续接入真实查询服务时，下游
调用失败应返回服务错误。

Cookie 缺失、无法解密、已过期或没有有效 `mail` 时，保持返回 `401`。

## 新增 verify-session 接口

### 请求

```http
POST /v2/login/verify-session
Content-Type: application/json
Cookie: c360_oa_user_info=<浏览器自动携带>
```

```json
{
  "tenantID": "tenant-id"
}
```

请求参数规则：

- `tenantID` 必填，必须是门店查询接口返回的租户 ID。
- UI 不提交手机号、邮箱、用户 ID、用户信息、完整门店对象或任何 Token。
- 手机号由服务端根据已验证的 OA 邮箱查询配置表，UI 不能覆盖。
- OA 用户从本次请求经过校验的 Cookie Context 中取得，不信任请求 Body。

即使 UI 事先查询过门店，新接口仍必须重新调用 IAM
`ListLoginTenants(userId)`，确认 `tenantID` 确实属于当前映射的 UserCenter 用户，
不能只信任 UI 提交的租户 ID。

### 成功响应

成功时返回 `200 OK`，响应结构与短信登录保持一致：

```json
{
  "loginContext": {
    "user": {
      "userId": "usercenter-user-id",
      "email": "xuying@camera360.com",
      "cc": 86,
      "mobile": "18008008005",
      "nickname": "示例用户"
    },
    "tenant": {
      "id": "tenant-id",
      "name": "门店名称"
    },
    "authorization": {
      "tokenType": "Bearer",
      "accessToken": "<BFF 生成的认证凭证>",
      "expiresAt": "<IAM Token 与租户选择中较早的过期时间>"
    },
    "permission": {
      "actorChain": {},
      "tenantSelection": {},
      "requestedScope": {}
    }
  }
}
```

示例只描述字段结构，不写入真实用户信息或可复用 Token。`user` 中的 UserCenter
Token、Token 过期字段和第三方 Access Token 必须继续清空。

### 失败响应原则

- OA Cookie 缺失、无效或过期：返回 `401 Unauthorized`。
- OA 邮箱没有配置手机号映射：返回 `403 Forbidden`，且不调用 UserCenter。
- `tenantID` 为空：返回 `400 Bad Request`。
- `tenantID` 不属于当前映射用户：返回 `403 Forbidden`。
- UserCenter 返回空 `userId` 或空 Token：登录失败，不生成部分 loginContext。
- UserCenter 或 IAM 调用失败：按下游服务错误返回，不伪装成 Cookie 失效。
- 任一步失败时，不得返回半成品 authorization 或任何原始 Token。

## 服务端调用链路

```text
POST /v2/login/verify-session
  -> RequireOACookie 读取并校验 c360_oa_user_info
  -> 从请求 Context 取得经过验证的 OA 用户 mail、name
  -> 校验请求 Body 中 tenantID 非空
  -> EmailMobileResolver 使用已验证的 mail 查询服务端配置表
  -> 得到映射 mobile，cc 暂时固定为 86
  -> UserCenter.GetUserByMobile(mobile, cc, withToken=true)
  -> 校验 UserCenter 返回非空 userId 和非空 Token
  -> IAM.MembershipAdministrationService.ListLoginTenants(userId)
  -> 按 tenantID 匹配并取得可信 LoginTenant
  -> IAM.AuthenticationService.Authenticate(userId, UserCenter Token)
  -> IAM.AuthenticationService.SelectTenant(IAM Token, tenantID)
  -> IAM.TenantIdentityAccessService.ResolveTenantContext(...)
  -> 编码 BFF Bearer 凭证
  -> 清除响应用户中的 UserCenter Token 等敏感字段
  -> 返回 loginContext
```

## 与短信登录的复用边界

短信登录在完成 `MobileVerifyLogin` 后，已有一套完整的登录上下文生成逻辑：

1. 校验用户是否属于指定租户。
2. 使用 UserCenter Token 向 IAM 执行 `Authenticate`。
3. 使用 IAM Access Token 执行 `SelectTenant`。
4. 调用 `ResolveTenantContext` 获取可信组织范围。
5. 生成 BFF Bearer 凭证和最终 `LoginContext`。

新接口与短信登录的区别只在“如何证明用户身份并取得 UserCenter Token”：

```text
短信登录：手机号 + 短信验证码 -> MobileVerifyLogin -> UserCenter Token
扫码登录：OA Cookie -> 邮箱手机号配置映射 -> GetUserByMobile(withToken=true) -> UserCenter Token
```

取得 UserCenter 用户和 Token 后，两条流程调用同一套“租户确认 + IAM 登录上下文
生成”内部能力，不在 v2 中复制安全敏感逻辑。

为尽量保证 v1 不受影响，本次不修改现有 `v1/account.go` 的短信登录代码。新增
`v1/login_bridge.go`，由桥接方法调用原有私有 `loginTenant`、`buildLoginContext`
和响应类型；只有 v2 使用该桥接方法，现有 v1 HTTP 处理函数不经过桥接层。

## 临时邮箱手机号配置表

本阶段在运行环境配置中维护映射表，模拟未来邮箱手机号查询服务：

```yaml
oaLogin:
  emailMobileMappings:
    - email: xuying@camera360.com
      mobile: "18008008005"
    - email: fenghaoran@camera360.com
      mobile: "18048530227"
```

邮箱来自 OA Cookie 验证后写入 Context 的用户信息，不由 UI 提交。查询前会去除
首尾空格并转为小写。手机号也不由 UI 提交；邮箱没有对应配置时，session 和登录
接口均返回 `403`。配置使用列表而不是将邮箱作为 YAML key，避免配置加载器把邮箱
中的 `.` 误识别为层级分隔符。国家区号 `cc=86` 仍为临时固定值。

正式链路应替换为：

```text
经过验证的 OA mail
  -> 邮箱手机号映射服务
  -> 真实 mobile、cc
  -> UserCenter 与 IAM 登录链路
```

临时实现会将每个已配置 OA 邮箱映射到指定的 UserCenter 用户和 IAM 主体。配置
错误会使用户获得错误手机号对应的租户、权限和 Bearer 凭证，因此该表只能用于
受控联调环境，不能作为正式生产身份映射。

## UserCenter Token 探测结果

2026-08-17 已通过显式启用的一次性集成测试确认：

- BFF 能够连接当前 `fhr` 环境的 UserCenter gRPC 地址。
- 请求携带 `AppID=smartPhotoStudio` 时，
  `GetUserByMobile(mobile="18048530227", cc=86, withToken=true)` 返回非空
  `userId` 和非空 Token。
- 返回的 `tokenExpire` 为 `2592000` 秒（30 天）。测试和日志未输出 Token 内容。
- 该底层 gRPC 调用本身不读取 OA Cookie；正式 HTTP 接口必须在调用前通过
  `RequireOACookie`，避免公开的手机号 Token 交换能力。

2026-08-17 进一步通过显式 IAM 完整链路探测确认：

- UserCenter 返回的 Token 能够通过当前 IAM `Authenticate`。
- IAM 返回非空 Access Token、主体 ID 和过期时间。
- IAM 能够查询到有效租户、完成 `SelectTenant`，并通过
  `ResolveTenantContext` 返回组织权限范围。
- 探测未输出 UserCenter Token 或 IAM Access Token 内容。

技术链路已经验证可行。正式使用仍需确保业务和安全规则允许在 OA Cookie 验证后
调用该服务端登录交换能力。

## 为什么使用 POST

`POST /v2/login/verify-session` 会向 UserCenter 获取 Token、向 IAM 执行认证和租户
选择，并生成新的 BFF Bearer 凭证。这不是单纯读取现有状态，使用 POST 比改造
`GET /v2/auth/session` 更符合接口语义，也避免把 session 扩展成签发 IAM/BFF
凭证的登录接口。session 本次只增加手机号，不建立完整应用登录上下文。

UI 不应在每个页面或并发请求中重复调用该接口。它只用于 OA 扫码回跳后建立应用
登录上下文，或现有应用 authorization 已不可用且需要重新登录时调用。

## 安全要求

- 新接口必须注册 `RequireOACookie`，不能因为 UI 已调用 session 而省略认证。
- OA Cookie、解密后的 OA Token、UserCenter Token、IAM 原始 Access Token 不得
  出现在应用日志、错误响应、测试快照或文档示例中。
- 只信任 `RequireOACookie` 写入 Context 的 OA 用户，不信任 UI 提交的身份字段。
- 不允许 UI 指定手机号；未来手机号也必须由经过验证的 OA 邮箱在服务端映射。
- UI 只提交 `tenantID`，服务端必须重新验证用户和租户的成员关系。
- 返回给 UI 的 `authorization.accessToken` 继续使用现有 BFF 编码凭证，不直接
  返回 OA Token、UserCenter Token 或 IAM 原始 Token。
- `authorization.expiresAt` 继续取 IAM Token 和租户选择有效期中的较早值。
- 任一步失败都不得返回部分 `loginContext` 或半成品 Token。
- 配置映射方案必须明确标记为临时方案，并在邮箱映射服务接入后删除。

## 预计代码变更范围

实际涉及：

- `internal/application/v2/`
  - 为 session 成功响应新增 `user.mobile`，当前通过配置表按 OA 邮箱查询。
  - 新增 `EmailMobileResolver`，模拟未来邮箱手机号服务。
  - 新增扫码登录请求、路由和登录编排代码。
  - 为新 POST 路由注册 `RequireOACookie`。
  - 保持现有 session Cookie 校验和 `Auth.Logout` 行为不变。
  - 新增扫码登录单元测试。
- `internal/application/routers.go`
  - 在 `/v2` 下注册新的 `/login/verify-session` 路由。
- `internal/application/v1/login_bridge.go`
  - 新增仅供 v2 使用的登录桥接方法，复用原有租户确认和 IAM 登录上下文能力。
  - `internal/application/v1/account.go` 恢复并保持原样，v1 短信登录不经过桥接层。
- `internal/application/wire.go`、`cmd/app/wire_gen.go`
  - 根据最终共享组件结构更新依赖注入。
- `configs/config.fhr.yaml`
  - 补充构建 IAM 权限上下文必需的 `iamServiceID`。
  - 配置当前联调使用的 OA 邮箱手机号映射表。

现有一次性 UserCenter Token 集成探测测试保留为显式启用，不挂载到 `main`，普通
`go test` 和 `make run` 不会触发真实 Token 请求。

## 测试与验收

1. `GET /v2/auth/session` 成功响应新增正确的 `user.mobile`；原有
   `id/name/email` 和认证失败响应保持不变。
2. 新接口无 OA Cookie、Cookie 无效或过期时返回 `401`，且不调用 UserCenter/IAM。
3. 新接口 Body 缺少 `tenantID` 时返回 `400`。
4. 有效 OA Cookie 会按已验证邮箱查询服务端配置表，并使用映射手机号、`cc=86`
   和 `withToken=true` 查询 UserCenter，UI 无法覆盖邮箱或手机号。
5. OA 邮箱没有配置映射时返回 `403`，且不调用 UserCenter。
6. UserCenter 返回空 `userId` 或空 Token 时登录失败。
7. 新接口重新查询用户门店；提交不属于该用户的 `tenantID` 时返回 `403`。
8. 有效租户依次完成 IAM Authenticate、SelectTenant 和 ResolveTenantContext。
9. 成功响应包含非空 `user`、`tenant`、`authorization`、`permission`。
10. 响应用户中不包含 UserCenter Token 或第三方 Access Token。
11. 响应和日志中不出现 OA Cookie、OA Token、UserCenter Token 或 IAM 原始
    Access Token。
12. UserCenter/IAM 下游失败时，不错误地返回“OA Cookie 已过期”。
13. `/v2/auth/logout` 行为保持不变。
14. 现有 v1 账号、会话接口测试通过，短信验证码登录契约保持不变。

## 联调与上线前待确认

1. 新接口已实现为 `POST /v2/login/verify-session`。
2. 请求 Body 已实现为只包含 `tenantID`，手机号完全由服务端决定。
3. 当前联调阶段使用 session 返回的 `mobile` 调用公开的
   `GET /v1/account/login/tenants?mobile=...` 展示门店；未来邮箱映射接入后再设计
   受 OA Cookie 保护且不接收手机号的 v2 门店查询接口。
4. 邮箱手机号映射当前集中配置在 `config.fhr.yaml`，UI 不能覆盖。
5. 已确认 UserCenter 返回的 Token 能完成 IAM Authenticate、租户选择和权限解析。
6. 上线前需获得业务和安全规则许可，可在 OA Cookie 验证后调用
   `GetUserByMobile(withToken=true)` 完成服务端登录交换。
7. 是否明确接受：临时阶段每个 OA 用户会获得配置手机号对应的 IAM 身份、租户和
   权限，错误映射存在越权风险，该方案仅用于受控联调，不能上线生产。
