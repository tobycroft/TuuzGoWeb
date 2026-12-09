package app_conf

import (
	"crypto/rand"
	"encoding/hex"
	"log"
	"os"
	"strconv"
	"strings"

	"github.com/Unknwon/goconfig"
	"main.go/tuuz/ConfEnv"
)

var Project = "tuuzgoweb"

// Debug 是 TestMode 下的调试凭据。首次生成 conf.ini 时写入随机值，不再使用固定默认值。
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
	for attempt := 0; attempt < 3; attempt++ {
		cfg, err := goconfig.LoadConfigFile(confFile)
		if err != nil {
			// 不能用 &goconfig.ConfigFile{}：其内部 data map 为 nil，SetValue 会 panic。
			cfg, _ = goconfig.LoadFromReader(strings.NewReader(""))
		}

		value, err := cfg.GetSection("app")
		if err != nil {
			cfg.SetValue("app", "Project", Project)
			cfg.SetValue("app", "Debug", randomSecret())
			cfg.SetValue("app", "TestMode", "false")
			cfg.SetValue("app", "AppMode", AppMode)
			cfg.SetValue("app", "WebsocketKey", randomSecret())
			if err := saveConf(cfg); err != nil {
				log.Fatalf("无法写入 %s: %v", confFile, err)
			}
			continue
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

		if secure, err := cfg.GetSection("secure"); err == nil {
			AllowOrigins = splitList(ConfEnv.Or(secure["AllowOrigins"], "SECURE_ALLOW_ORIGINS"))
			TrustedProxies = splitList(ConfEnv.Or(secure["TrustedProxies"], "SECURE_TRUSTED_PROXIES"))
			WhitelistIPs = splitList(ConfEnv.Or(secure["WhitelistIPs"], "SECURE_WHITELIST_IPS"))
			if n, err := strconv.Atoi(ConfEnv.Or(secure["RateLimitPerMinute"], "SECURE_RATE_LIMIT_PER_MINUTE")); err == nil && n > 0 {
				RateLimitPerMinute = n
			}
		}
		return
	}
	log.Fatalf("%s 的 [app] 段无法初始化", confFile)
}

func saveConf(cfg *goconfig.ConfigFile) error {
	if err := goconfig.SaveConfigFile(cfg, confFile); err != nil {
		return err
	}
	// conf.ini 里存着数据库口令、调试凭据和 WebSocket 密钥，不应被同机其他用户读取
	return os.Chmod(confFile, 0600)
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

func randomSecret() string {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		log.Fatalf("无法生成随机密钥: %v", err)
	}
	return hex.EncodeToString(b)
}
