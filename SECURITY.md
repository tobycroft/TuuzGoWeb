# 安全策略

## 支持版本

| 版本 | 是否支持 |
| --- | --- |
| v1.3.x 及之后 | 是 |
| v1.2.x 及更早 | 否，请升级 |

本仓库是多个下游项目的公共底层库。安全修复会发在 `master`，并打 `fix` 标签；下游需要主动升级并回归。

## 上报漏洞

请在 GitHub 上开一个 private security advisory（不要公开发 issue），说明受影响版本、复现步骤和影响范围。确认后我们会尽快修复并通知你。

## 部署必读

框架默认值偏向"不信任"，以下配置必须由部署方确认：

1. **反向代理**：`conf.ini` 的 `[secure] TrustedProxies` 必须填实际代理网段（例如 `127.0.0.1/32`）。留空时 gin 会忽略 `X-Forwarded-For`，`ClientIP()` 取直连地址；若站点挂在 nginx 后面，全站会共用一个限流桶。**不要填 `0.0.0.0/0`**，那会允许任何人伪造转发头绕过限流。
2. **跨域**：`[secure] AllowOrigins` 留空表示拒绝一切跨域。需要跨域时填写完整 Origin（含协议和端口），不要用 `*`。
3. **数据库 TLS**：默认 `tls=preferred` 只加密不校验证书。数据库走公网时请设置 `tls=custom` 并在 `tls_ca` 指定 PEM 格式 CA 证书路径。
4. **静态目录**：`FileSavePath`（默认 `public`) 由外部静态服务器托管。务必为它配置 `X-Content-Type-Options: nosniff`，并禁止执行上传目录里的脚本。
5. **鉴权**：`BaseController.LoginedController()` 不会自动挂载到业务路由。任何写操作（尤其是上传）都需要显式 `route.Use(...)` 或作为路由中间件传入。
6. **WebSocket 凭据**：握手时 `wskey` / `uid` / `token` 可以从 query 传递（浏览器不能给握手设置自定义 header）。开启 access log 时请对这些参数脱敏。
7. **`conf.ini`**：包含数据库口令、调试密钥和 WebSocket 密钥，首次生成时会设为 `0600`。请不要提交到版本控制。

## 破坏性变更

- AES1 已改为 AES-GCM（`nonce || ciphertext || tag`），旧 CBC 密文需由旧服务重加密。
- RSA 加解密与签名函数现在返回 `error`；`GenerateToken()`、`db_conf.Dsn()` 签名已变化。
- Token 表新增 `expire_at`，上线前必须执行 `migrations/001_token_expire_at.sql`。
- `RET` 的业务失败现在返回真实 HTTP 状态码（401/403/404/429/500），不再恒为 200。
- 上传白名单已移除 `.txt` / `.csv`，避免静态服务器 MIME 猜测导致存储型 XSS。
