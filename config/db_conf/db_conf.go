package db_conf

import "errors"

// DbTLS 是 MySQL 连接的 TLS 模式。preferred 在服务端支持时启用加密，
// 不支持时回退明文；可用 conf.ini 的 [database] tls 覆盖。
var DbTLS = "preferred"

// Dsn 已废弃。数据库连接信息统一从 conf.ini 的 [database] 段读取，
// 不再提供内置的默认凭据。
func Dsn() (string, error) {
	return "", errors.New("db_conf.Dsn 已废弃，请在 conf.ini 的 [database] 段配置 dbhost / dbport / dbname / dbuser / dbpass")
}
