package app_conf

import "time"

const SecureJson = false
const SecureJsonPrefix = "tuuzgoweb"

const HeaderAuthMode = true

// TokenTTL 是登录 token 的有效期，超时后需要重新登录。
const TokenTTL = 7 * 24 * time.Hour

// MaxPageLimit 是分页接口单页条数上限，防止 limit 过大导致全表扫描。
const MaxPageLimit = 100

// MaxRequestBodySize 是普通请求体的大小上限（multipart 上传走 UploadMaxSize）。
// gin 默认不限制 x-www-form-urlencoded 的 body，一个 30MB 的表单再被 PostAny/PostArray
// 解析成 map/slice 会放大数倍内存，足以作为 DoS 手段。
const MaxRequestBodySize = 4 << 20 // 4 MiB

// LogSql 控制是否把完整 SQL 写进日志。SQL 里可能带有 token、密码等字段值，默认关闭。
const LogSql = false

// RateLimitPerMinute 是单 IP 每分钟的请求上限，0 表示关闭限流。
// 可以在 conf.ini 的 [secure] 段用 RateLimitPerMinute 覆盖。
var RateLimitPerMinute = 600
