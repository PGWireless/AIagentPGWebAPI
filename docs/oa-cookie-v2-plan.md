# OA Cookie V2 接口计划

## 目标

在现有服务中新增 OA Cookie 认证和 `/v2` 接口，不修改既有的 `/v1`
登录及业务接口。

浏览器自动携带 OA Cookie。BFF 校验 Cookie，以 `mail` 作为当前用户的稳定
唯一标识；Cookie 缺失、无效或过期时，返回 `401`。

## 已确认信息

- OA Cookie 名称：`c360_oa_user_info`。
- 解密后可得到 `mail`、`name`、`token`。
- `mail` 是当前用户的唯一身份标识。
- UI 不在请求体、查询参数、本地存储或应用日志中传递或保存用户身份、OA
  Token、Cookie 字段。
- 本地研发域名为 `turing-vision-local.pinguo.cn`，通过 hosts 文件映射到
  `127.0.0.1`。
- Cookie 联调必须使用 HTTPS。仅配置 hosts 不会使 `Secure` Cookie 在 HTTP
  请求中生效。

## 路由

公共路由：

| 方法 | 路径 | 用途 |
|---|---|---|
| GET | `/ping` | 已有进程健康检查，保持不变。 |
| GET | `/v2/auth/session` | 校验 OA Cookie 并返回已验证的当前用户。 |
| POST | `/v2/auth/logout` | 在允许时清除浏览器认证 Cookie；始终返回 `204`。 |
| POST | `/v2/login/verify-session` | 校验 OA Cookie，以选定租户建立完整应用登录上下文。 |

受保护路由：

```text
/v2/...
```

后续新增的每个 `/v2` 业务路由均使用 OA Cookie 认证中间件。会话检查和登出
接口按各自的明确行为处理，不放入受保护业务路由组。

## 认证流程

```text
浏览器请求 /v2/...
  -> 浏览器自动携带 OA Cookie
  -> BFF 读取并解密 c360_oa_user_info
  -> BFF 取得 mail、name、token
  -> BFF 使用所需凭证调用 OA 校验接口
  -> 校验成功：将已验证用户写入请求 Context，继续执行
  -> Cookie 缺失、无效或过期：返回 HTTP 401
```

已验证用户只保存在单次请求的 Context 中。Cookie 原文、解密后的 Token 和 OA
回跳数据不得写入日志。

## 会话检查接口契约

`GET /v2/auth/session` 仅在 OA Cookie 校验成功时返回 `200`：

```json
{
  "user": {
    "id": "user@example.com",
    "name": "示例用户",
    "email": "xuying@camera360.com",
    "mobile": "18008008005"
  }
}
```

`user.id` 和 `user.email` 均使用已验证的 `mail`。`user.mobile` 当前使用已验证的
`mail` 查询服务端配置表；邮箱未配置时返回 `403`。该配置表用于模拟未来邮箱手机
号映射服务，UI 不能提交或覆盖邮箱和手机号。租户和权限信息不由 session 返回。

认证失败返回 `401`，不得返回 Cookie 数据或可复用 Token。

## 登出接口契约

`POST /v2/auth/logout` 始终返回 `204 No Content`。

请求无请求体和业务查询参数。该接口不要求当前 Cookie 有效：Cookie 缺失、过期
或无法解密时也必须执行清理并返回 `204`，保证重复调用具有相同结果。

成功响应示例：

```http
HTTP/1.1 204 No Content
Set-Cookie: c360_oa_user_info=; Max-Age=0; Expires=Thu, 01 Jan 1970 00:00:00 GMT; Path=/; Domain=.pinguo.cn; HttpOnly; Secure; SameSite=Lax
```

响应不得包含 Body，不得返回退出前的用户信息、Cookie 原文或 OA Token。

### Cookie 删除原理

浏览器删除 Cookie 的本质是：服务端发送一个同名、同 Domain、同 Path，且已经
过期的 Cookie。以下三个属性共同确定需要删除的 Cookie：

```text
名称 + Domain + Path
```

因此，正式实现必须与 OA 原 Cookie 保持一致：

- 名称：`c360_oa_user_info`。
- Domain：已确认是 `.pinguo.cn`。
- Path：已确认是 `/`。
- `HttpOnly`、`Secure`、`SameSite`：清理响应沿用 OA Cookie 的安全属性。
- 同时设置 `Max-Age=0` 和过去时间的 `Expires`，兼容不同浏览器。

Go 标准库可能将响应头中的 Domain 规范化输出为 `pinguo.cn`。按照现行 Cookie
规范，Domain 属性开头的点会被浏览器忽略，因此它与 `.pinguo.cn` 的作用相同。

如果 OA Cookie 是 host-only Cookie，响应不能添加 `Domain`；如果 OA Cookie 的
Domain 是 `.pinguo.cn`，响应必须设置相同 Domain。两种 Cookie 可能同名共存，
因此不能在未确认属性时假设其中一种已经被正确删除。

### 登出时序

```text
UI
  -> POST /v2/auth/logout（浏览器自动携带 Cookie）
  -> BFF 不解析、不记录 Cookie，也不要求认证成功
  -> BFF 返回用于过期同名 Cookie 的 Set-Cookie
  -> 浏览器删除匹配名称、Domain、Path 的 Cookie
  -> UI 再调用 GET /v2/auth/session
  -> BFF 返回 401，确认本地登录态已清除
  -> UI 跳转 /pgaalogin 或 OA 登录入口
```

### OA 服务端会话

清除浏览器 Cookie 只会清除当前浏览器登录态，不一定会撤销 OA 服务端的 Token
或统一登录会话。当前需求需要确认登出的安全语义：

- 若只要求退出当前系统，清除本系统可见的 OA Cookie即可。
- 若要求退出整个 OA 单点登录，必须调用 OA 提供的登出/Token 撤销接口；当前工程
  尚未取得该接口契约。
- 若 OA Cookie 由 OA 域设置且本 BFF 无权覆盖，则 `/v2/auth/logout` 必须调用 OA
  统一登出能力，或返回/跳转至 OA 的受支持登出流程。

### 前端调用要求

UI 通过同源 `/api` 代理调用时，代理应将 `Set-Cookie` 原样返回浏览器。若 UI
跨域直连 Web API，请求必须携带凭证，例如 `credentials: "include"`，服务端
CORS 也必须允许指定 Origin 和凭证。

前端收到 `204` 后应清理自身非敏感的页面状态，然后用 `/v2/auth/session` 返回
`401` 作为 Cookie 已失效的验收依据。前端 JavaScript 不读取或删除 HttpOnly
Cookie。

### 安全要求

- 登出使用 `POST`，不得使用 `GET`，避免预加载、爬虫或链接访问触发退出。
- 不把 Cookie、解密结果、OA Token 写入请求日志、响应、错误或测试快照。
- `204` 响应不区分“原本已登录”和“原本未登录”，避免泄露登录状态。
- 正式环境只通过 HTTPS 提供接口。
- 若 Cookie 使用 `SameSite=None` 或存在跨站调用，需要在实现前补充 CSRF 防护；
  当前预期 `SameSite=Lax` 且经同源 `/api` 代理调用。

### 验收标准

1. 携带有效 Cookie 调用 logout，返回 `204` 且响应包含正确的过期 `Set-Cookie`。
2. logout 后再次调用 `/v2/auth/session`，返回 `401`。
3. 不携带 Cookie 调用 logout，仍返回 `204`。
4. 连续调用 logout 两次，两次均返回 `204`。
5. 响应无 Body，日志中不出现 Cookie 原文或 Token。
6. 旧 `/v1` 接口和认证行为不受影响。

## 实现边界

新增代码放在 `internal/application/v2/` 下，并注册为 `/v2` 路由组。已有的
`internal/application/v1/`、旧 Bearer Token 逻辑和既有路由均保持不变。

现有 `server.LoginRequired` 可以作为 Cookie 解码逻辑的参考，但不能修改。新的
v2 中间件必须返回 `401`、执行本计划要求的 OA 校验，并且不得影响旧路由。

## 待确认信息

1. OA 校验接口地址、HTTP 方法、请求格式、成功响应，以及无效/过期的失败响应。
2. OA Cookie 的 `Secure`、`HttpOnly`、`SameSite` 属性。
3. `turing-vision-local.pinguo.cn` 的本地 HTTPS 终止方式和端口。

## 当前实现状态

第一阶段已实现本地 Cookie 解密与有效期校验：缺失、解密失败或超过 30 天的
Cookie 返回 `401`。OA Token 的远程校验接口尚未提供，因此当前版本尚未调用 OA
进行实时校验；该能力必须在接口信息确认后补充，才能作为生产认证方案使用。

logout 已按确认的 Domain `.pinguo.cn` 和 Path `/` 发送过期 Cookie。`Secure`
属性根据当前请求的 TLS 状态或可信反向代理传入的 `X-Forwarded-Proto=https`
设置：本地 HTTP 联调可以完成删除，正式 HTTPS 环境会返回带 `Secure` 的清理
Cookie。本需求只退出当前图灵智影系统，不撤销 OA 服务端的统一登录会话。
