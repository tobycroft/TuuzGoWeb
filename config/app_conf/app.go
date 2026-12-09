package app_conf

import (
	"os"
	"strconv"
	"strings"

	"github.com/Unknwon/goconfig"
	"main.go/tuuz/ConfEnv"
)

var Project = "tuuzgoweb"

// Debug 是 TestMode 下的调试凭据。conf.ini 不存在时由自动生成的 .env 写入随机值。
var Debug = ""
var TestMode = false
var AppMode = "release"
var WebsocketKey = ""

// AllowOrigins 是允许跨域的 Origin 白名单。留空表示不返回任何 CORS 头。
var AllowOrigins []string

// TrustedProxies 是可信反向代理网段，只有来自这些地址的 X-Forwarded-For 才会被采信。
// 留空表示完全忽略客户端提供的转发头。
var TrustedProxies []string

// WhitelistIPs 是限流白名单，命中的客户端 IP 不受 RateLimitPerMinute 限制。
var WhitelistIPs []string

const confFile = "conf.ini"

func init() {
	_ready()
}

func _ready() {
	// conf.ini 不存在或缺少配置段时不再自动生成 conf，
	// 改为完全走 environment（ConfEnv 会在 conf.ini 缺失时自动生成 .env）
	var value map[string]string
	var secure map[string]string
	if cfg, err := goconfig.LoadConfigFile(confFile); err == nil {
		value, _ = cfg.GetSection("app")
		secure, _ = cfg.GetSection("secure")
	}

	if v := ConfEnv.Or(value["Project"], "APP_PROJECT"); v != "" {
		Project = v
	}
	if v := ConfEnv.Or(value["Debug"], "APP_DEBUG_KEY"); v != "" {
		Debug = v
	}
	// ThinkPHP 兼容：APP_DEBUG 是布尔调试开关，conf.ini TestMode 非空时优先
	test_mode := ConfEnv.Or(value["TestMode"], "APP_TEST_MODE")
	if test_mode == "" {
		test_mode = os.Getenv("APP_DEBUG")
	}
	TestMode = test_mode == "true"
	if v := ConfEnv.Or(value["AppMode"], "APP_MODE"); v != "" {
		AppMode = v
	}
	if v := ConfEnv.Or(value["WebsocketKey"], "APP_WEBSOCKET_KEY"); v != "" {
		WebsocketKey = v
	}

	AllowOrigins = splitList(ConfEnv.Or(secure["AllowOrigins"], "SECURE_ALLOW_ORIGINS"))
	TrustedProxies = splitList(ConfEnv.Or(secure["TrustedProxies"], "SECURE_TRUSTED_PROXIES"))
	WhitelistIPs = splitList(ConfEnv.Or(secure["WhitelistIPs"], "SECURE_WHITELIST_IPS"))
	if n, err := strconv.Atoi(ConfEnv.Or(secure["RateLimitPerMinute"], "SECURE_RATE_LIMIT_PER_MINUTE")); err == nil && n > 0 {
		RateLimitPerMinute = n
	}
}

func splitList(v string) []string {
	if strings.TrimSpace(v) == "" {
		return nil
	}
	parts := strings.Split(v, ",")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		if p = strings.TrimSpace(p); p != "" {
			out = append(out, p)
		}
	}
	return out
}
