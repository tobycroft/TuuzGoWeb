package database

import (
	"log"
	"net"
	"os"
	"time"

	mysql "github.com/go-sql-driver/mysql"
	"github.com/tobycroft/gorose-pro"
	"main.go/config/app_conf"
	"main.go/tuuz/Log"
)

var Database *gorose.Engin

func init() {
	_ready()
	_conn()
}

func _ready() {
	need = os.Getenv("DB_NEED")
	retry = os.Getenv("DB_RETRY")
	dbname = os.Getenv("DB_NAME")
	dbuser = os.Getenv("DB_USER")
	dbpass = os.Getenv("DB_PASS")
	dbhost = os.Getenv("DB_HOST")
	dbport = os.Getenv("DB_PORT")
	if dbport == "" {
		dbport = "3306"
	}
}

func _conn() {
	if need == "true" {
		if dbhost == "" || dbport == "" || dbuser == "" || dbname == "" {
			log.Panic("database enabled but configuration is incomplete")
		}
		var err error
		Database, err = gorose.Open(DbConfig())
		if err != nil {
			if retry == "true" {
				Log.Dbrr(err, "database not connect")
				time.Sleep(1)
				_conn()
			} else {
				log.Panic(err)
			}
		}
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
	cfg := mysql.NewConfig()
	cfg.User = dbuser
	cfg.Passwd = dbpass
	cfg.Net = "tcp"
	cfg.Addr = net.JoinHostPort(dbhost, dbport)
	cfg.DBName = dbname
	cfg.ParseTime = true
	cfg.Loc = app_conf.TimeZone
	cfg.Params = map[string]string{"charset": "utf8mb4"}
	return cfg.FormatDSN()
}

var need string
var retry string
var dbname string
var dbuser string
var dbpass string
var dbhost string
var dbport string
