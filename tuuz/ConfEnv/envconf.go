package ConfEnv

import (
	"crypto/rand"
	"encoding/hex"
	"os"
	"strings"

	"github.com/Unknwon/goconfig"
)

/*
 * 配置装载顺序：
 *  1. 读取 .env 文件写入 environment（真实环境变量优先，不会被 .env 覆盖）
 *  2. 各配置消费方优先读取 conf.ini，conf.ini 值为空时回退到 environment（Or 助手）
 *
 * conf.ini 不存在或损坏时，自动生成 .env 模板并加载（平替原先自动生成 conf.ini 的行为）。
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

const env_file = ".env"
const conf_file = "conf.ini"

func init() {
	load_dotenv(env_file)
	load_conf(conf_file)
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

func load_conf(path string) {
	cfg, err := goconfig.LoadConfigFile(path)
	if err != nil {
		// conf.ini 不存在或损坏：自动生成 .env 模板并加载（平替原先自动生成 conf.ini 的行为）
		if _, statErr := os.Stat(env_file); statErr != nil {
			if genErr := generate_env(env_file); genErr == nil {
				load_dotenv(env_file)
			}
		}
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

func generate_env(path string) error {
	debug_key, err := random_secret()
	if err != nil {
		return err
	}
	ws_key, err := random_secret()
	if err != nil {
		return err
	}

	var builder strings.Builder
	builder.WriteString("# tuuzgoweb 自动生成的环境配置（conf.ini 不存在时生成）\n")
	builder.WriteString("# 修改后重启生效；conf.ini 中的非空值仍会覆盖本文件\n\n")
	builder.WriteString("# [app]\n")
	builder.WriteString("APP_DEBUG=false\n")
	builder.WriteString("APP_PROJECT=tuuzgoweb\n")
	builder.WriteString("APP_DEBUG_KEY=" + debug_key + "\n")
	builder.WriteString("APP_MODE=release\n")
	builder.WriteString("APP_WEBSOCKET_KEY=" + ws_key + "\n\n")
	builder.WriteString("# [database]\n")
	builder.WriteString("DB_NEED=false\n")
	builder.WriteString("DB_RETRY=false\n")
	builder.WriteString("DB_NAME=\nDB_USER=\nDB_PASS=\n")
	builder.WriteString("DB_HOST=127.0.0.1\nDB_PORT=3306\nDB_CHARSET=utf8mb4\n")
	builder.WriteString("DB_TLS=preferred\nDB_TLS_CA=\n\n")
	builder.WriteString("# [secure]\n")
	builder.WriteString("SECURE_ALLOW_ORIGINS=\n")
	builder.WriteString("SECURE_TRUSTED_PROXIES=\n")
	builder.WriteString("SECURE_WHITELIST_IPS=\n")
	builder.WriteString("SECURE_RATE_LIMIT_PER_MINUTE=600\n\n")
	builder.WriteString("# [mongo]\n")
	builder.WriteString("MONGO_NEED=false\nMONGO_RETRY=false\n")
	builder.WriteString("MONGO_AUTH=\nMONGO_DBNAME=\nMONGO_DBUSER=\nMONGO_DBPASS=\n")
	builder.WriteString("MONGO_DBHOST=\nMONGO_DBPORT=\n\n")
	builder.WriteString("# [redis]\n")
	builder.WriteString("REDIS_HOST=\nREDIS_PORT=6379\nREDIS_PASSWORD=\n")
	builder.WriteString("REDIS_SELECT=0\nREDIS_TIMEOUT=5\nREDIS_USERNAME=\n")
	builder.WriteString("REDIS_ADDRESS=\nREDIS_DB=0\n\n")
	builder.WriteString("# [asms]\n")
	builder.WriteString("ASMS_NAME=\nASMS_TOKEN=\n")

	if err := os.WriteFile(path, []byte(builder.String()), 0600); err != nil {
		return err
	}
	// .env 中存着数据库口令和调试凭据，不应被同机其他用户读取
	return os.Chmod(path, 0600)
}

func random_secret() (string, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}

// Or 在 conf.ini 值为空时回退到 environment（.env 或真实环境变量）
func Or(conf_value string, env_key string) string {
	if conf_value != "" {
		return conf_value
	}
	return os.Getenv(env_key)
}
