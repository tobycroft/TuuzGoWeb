package ConfEnv

import (
	"os"
	"strings"

	"github.com/Unknwon/goconfig"
)

/*
 * 配置装载顺序：
 *  1. 读取 .env 文件写入 environment（真实环境变量优先，不会被 .env 覆盖）
 *  2. 各配置消费方优先读取 conf.ini，conf.ini 值为空时回退到 environment（Or 助手）
 *
 * 即：conf.ini 非空值覆盖 environment，空值不覆盖（向后兼容旧部署方式）。
 */

type conf_item struct {
	Section string
	Key     string
	Env     string
}

var conf_mapping = []conf_item{
	// [app]
	// 注意：APP_DEBUG 按 ThinkPHP 惯例是布尔调试开关（映射 TestMode），
	// 调试凭据改用 APP_DEBUG_KEY，避免重名冲突
	{"app", "Project", "APP_PROJECT"},
	{"app", "Debug", "APP_DEBUG_KEY"},
	{"app", "TestMode", "APP_TEST_MODE"},
	{"app", "AppMode", "APP_MODE"},
	{"app", "WebsocketKey", "APP_WEBSOCKET_KEY"},
	// [database]
	{"database", "need", "DB_NEED"},
	{"database", "retry", "DB_RETRY"},
	{"database", "dbname", "DB_NAME"},
	{"database", "dbuser", "DB_USER"},
	{"database", "dbpass", "DB_PASS"},
	{"database", "dbhost", "DB_HOST"},
	{"database", "dbport", "DB_PORT"},
	{"database", "tls", "DB_TLS"},
	{"database", "tls_ca", "DB_TLS_CA"},
	// [secure]
	{"secure", "AllowOrigins", "SECURE_ALLOW_ORIGINS"},
	{"secure", "TrustedProxies", "SECURE_TRUSTED_PROXIES"},
	{"secure", "WhitelistIPs", "SECURE_WHITELIST_IPS"},
	{"secure", "RateLimitPerMinute", "SECURE_RATE_LIMIT_PER_MINUTE"},
	// [mongo]
	{"mongo", "need", "MONGO_NEED"},
	{"mongo", "retry", "MONGO_RETRY"},
	{"mongo", "dbauth", "MONGO_AUTH"},
	{"mongo", "dbname", "MONGO_DBNAME"},
	{"mongo", "dbuser", "MONGO_DBUSER"},
	{"mongo", "dbpass", "MONGO_DBPASS"},
	{"mongo", "dbhost", "MONGO_DBHOST"},
	{"mongo", "dbport", "MONGO_DBPORT"},
	// [redis]
	{"redis", "address", "REDIS_ADDRESS"},
	{"redis", "port", "REDIS_PORT"},
	{"redis", "username", "REDIS_USERNAME"},
	{"redis", "password", "REDIS_PASSWORD"},
	{"redis", "db", "REDIS_DB"},
	// [asms]
	{"asms", "name", "ASMS_NAME"},
	{"asms", "token", "ASMS_TOKEN"},
}

func init() {
	load_dotenv(".env")
	_override_env("conf.ini")
}

func load_dotenv(path string) {
	data, err := os.ReadFile(path)
	if err != nil {
		return
	}
	for _, line := range strings.Split(string(data), "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		line = strings.TrimPrefix(line, "export ")
		key, value, ok := strings.Cut(line, "=")
		if !ok {
			continue
		}
		key = strings.TrimSpace(key)
		value = strings.Trim(strings.TrimSpace(value), `"'`)
		if key != "" && os.Getenv(key) == "" {
			_ = os.Setenv(key, value)
		}
	}
}

func _override_env(path string) {
	cfg, err := goconfig.LoadConfigFile(path)
	if err != nil {
		// conf.ini 不存在时生成空模板，保持旧有的自动生成行为
		_ = os.WriteFile(path, []byte(default_conf()), 0644)
		return
	}
	for _, m := range conf_mapping {
		value, err := cfg.GetValue(m.Section, m.Key)
		if err != nil || value == "" {
			continue
		}
		_ = os.Setenv(m.Env, value)
	}
}

func default_conf() string {
	var builder strings.Builder
	current_section := ""
	for _, m := range conf_mapping {
		if m.Section != current_section {
			current_section = m.Section
			builder.WriteString("\n[" + m.Section + "]\n")
		}
		builder.WriteString(m.Key + " =\n")
	}
	return builder.String()
}

// Or 在 conf.ini 值为空时回退到 environment（.env 或真实环境变量）
func Or(conf_value string, env_key string) string {
	if conf_value != "" {
		return conf_value
	}
	return os.Getenv(env_key)
}
