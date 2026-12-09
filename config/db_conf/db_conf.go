package db_conf

import "errors"

// DbTLS 是 MySQL 连接的 TLS 模式。
// 注意：go-sql-driver 的 "preferred" / "skip-verify" 都对应 InsecureSkipVerify=true，
// 虽然加密了链路但不校验服务端证书，无法抵御中间人。
// 数据库走公网时应设为 "custom" 并用 [database] tls_ca 指定 CA 证书路径。
var DbTLS = "preferred"

// DbTLSCA 是 tls=custom 时使用的 PEM 格式 CA 证书路径。
var DbTLSCA = ""

// Dsn 已废弃。数据库连接信息统一从 conf.ini 的 [database] 段读取，
// 不再提供内置的默认凭据。
func Dsn() (string, error) {
	return "", errors.New("db_conf.Dsn 已废弃，请在 conf.ini 的 [database] 段配置 dbhost / dbport / dbname / dbuser / dbpass")
}
