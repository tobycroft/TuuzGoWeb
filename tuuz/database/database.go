package database

import (
	"crypto/tls"
	"crypto/x509"
	"errors"
	"log"
	"net"
	"os"
	"strings"
	"time"

	"github.com/Unknwon/goconfig"
	"github.com/go-sql-driver/mysql"
	"github.com/tobycroft/gorose-pro"
	"main.go/config/app_conf"
	"main.go/config/db_conf"
	"main.go/tuuz/ConfEnv"
	"main.go/tuuz/Log"
)

const customTLSName = "tuuz-custom"

var Database *gorose.Engin

const confFile = "conf.ini"

func init() {
	_ready()
	_conn()
}

func _ready() {
	for attempt := 0; attempt < 3; attempt++ {
		cfg, err := goconfig.LoadConfigFile(confFile)
		if err != nil {
			cfg, _ = goconfig.LoadFromReader(strings.NewReader(""))
		}

		value, err := cfg.GetSection("database")
		if err != nil {
			cfg.SetValue("database", "need", "true")
			cfg.SetValue("database", "retry", "false")
			cfg.SetValue("database", "dbname", "")
			cfg.SetValue("database", "dbuser", "")
			cfg.SetValue("database", "dbpass", "")
			cfg.SetValue("database", "dbhost", "")
			cfg.SetValue("database", "dbport", "")
			cfg.SetValue("database", "tls", db_conf.DbTLS)
			cfg.SetValue("database", "tls_ca", db_conf.DbTLSCA)
			if err := saveConf(cfg); err != nil {
				log.Fatalf("无法写入 %s: %v", confFile, err)
			}
			continue
		}

		need = ConfEnv.Or(value["need"], "DB_NEED")
		retry = ConfEnv.Or(value["retry"], "DB_RETRY")
		dbname = ConfEnv.Or(value["dbname"], "DB_NAME")
		dbuser = ConfEnv.Or(value["dbuser"], "DB_USER")
		dbpass = ConfEnv.Or(value["dbpass"], "DB_PASS")
		dbhost = ConfEnv.Or(value["dbhost"], "DB_HOST")
		dbport = ConfEnv.Or(value["dbport"], "DB_PORT")
		if v := ConfEnv.Or(value["tls"], "DB_TLS"); v != "" {
			db_conf.DbTLS = v
		}
		if v := ConfEnv.Or(value["tls_ca"], "DB_TLS_CA"); v != "" {
			db_conf.DbTLSCA = v
		}
		return
	}
	log.Fatalf("%s 的 [database] 段无法初始化", confFile)
}

func saveConf(cfg *goconfig.ConfigFile) error {
	if err := goconfig.SaveConfigFile(cfg, confFile); err != nil {
		return err
	}
	return os.Chmod(confFile, 0600)
}

// registerCustomTLS 注册带 CA 校验的 TLS 配置。
// preferred / skip-verify 虽然加密但不验证服务端证书，公网数据库必须用 custom。
func registerCustomTLS() error {
	if db_conf.DbTLS != "custom" {
		return nil
	}
	if db_conf.DbTLSCA == "" {
		return errors.New("tls=custom 时必须配置 [database] tls_ca")
	}
	pem, err := os.ReadFile(db_conf.DbTLSCA)
	if err != nil {
		return err
	}
	pool := x509.NewCertPool()
	if !pool.AppendCertsFromPEM(pem) {
		return errors.New("tls_ca 中没有有效的 PEM 证书")
	}
	return mysql.RegisterTLSConfig(customTLSName, &tls.Config{
		RootCAs:    pool,
		MinVersion: tls.VersionTLS12,
	})
}

// _conn 建连。旧实现在失败时递归调用自己，且 time.Sleep(1) 少了 time.Second
// 实际只睡 1 纳秒，数据库不可用时会变成 CPU 100% 的疯狂重试直到栈溢出。
func _conn() {
	if need == "false" {
		return
	}
	if err := registerCustomTLS(); err != nil {
		log.Panicf("数据库 TLS 配置错误: %v", err)
	}

	for {
		var err error
		Database, err = gorose.Open(DbConfig())
		if err == nil {
			return
		}
		if retry != "true" {
			log.Panic(err)
		}
		Log.Dbrr(err, "database not connect")
		time.Sleep(5 * time.Second)
	}
}

func DbConfig() *gorose.Config {
	var conf gorose.Config
	conf.Driver = "mysql"
	conf.SetMaxIdleConns = 20
	conf.SetMaxOpenConns = 300
	conf.Prefix = ""
	conf.Dsn = dsn_local()
	return &conf
}

func dsn_local() string {
	if dbhost == "" || dbport == "" || dbname == "" {
		log.Panic("conf.ini 的 [database] 段缺少 dbhost / dbport / dbname")
	}

	// 用驱动的 Config.FormatDSN 生成连接串。手拼后对 user/pass 做 QueryEscape 是错的：
	// go-sql-driver 只解码 dbname 和参数，不会解码用户名密码，会把 %40 当成字面量。
	cfg := mysql.NewConfig()
	cfg.User = dbuser
	cfg.Passwd = dbpass
	cfg.Net = "tcp"
	cfg.Addr = net.JoinHostPort(dbhost, dbport)
	cfg.DBName = dbname
	cfg.ParseTime = true
	// ThinkPHP 兼容：DB_CHARSET，默认 utf8mb4
	charset := os.Getenv("DB_CHARSET")
	if charset == "" {
		charset = "utf8mb4"
	}
	cfg.Params = map[string]string{"charset": charset}
	cfg.TLSConfig = db_conf.DbTLS
	if loc, err := time.LoadLocation(app_conf.TimeZoneLocation); err == nil {
		cfg.Loc = loc
	} else {
		cfg.Loc = app_conf.TimeZone
	}
	return cfg.FormatDSN()
}

var need string
var retry string
var dbname string
var dbuser string
var dbpass string
var dbhost string
var dbport string
