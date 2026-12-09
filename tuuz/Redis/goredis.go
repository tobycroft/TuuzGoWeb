package Redis

import (
	"context"
	"log"
	"os"
	"time"

	"github.com/redis/go-redis/v9"
	"github.com/tobycroft/Calc"
	"main.go/config/app_conf"
)

var goredis *redis.Client

func init() {
	_ready()
	_conn()
	newLimitter()
	go _keepAlive()
}

func _ready() {
	app_conf.Redicon_address = os.Getenv("REDIS_ADDRESS")
	app_conf.Redicon_port = os.Getenv("REDIS_PORT")
	app_conf.Redicon_username = os.Getenv("REDIS_USERNAME")
	app_conf.Redicon_password = os.Getenv("REDIS_PASSWORD")
	if rdb, err := Calc.Any2Int_2(os.Getenv("REDIS_DB")); err == nil {
		app_conf.Recion_db = rdb
	}
	if app_conf.Redicon_address != "" && app_conf.Redicon_port != "" {
		app_conf.Redicon_on = true
	}
}

func _conn() {
	if !app_conf.Redicon_on {
		return
	}
	options := redis.Options{
		Addr:         app_conf.Redicon_address + ":" + app_conf.Redicon_port,
		Username:     app_conf.Redicon_username,
		Password:     app_conf.Redicon_password, // no password set
		Network:      app_conf.Redicon_proto,
		DB:           app_conf.Recion_db, // use default DB
		MinIdleConns: app_conf.Redicon_MinIdleConn,
		DialTimeout:  app_conf.Recion_timeout_dial,
		WriteTimeout: app_conf.Recion_timeout_write,
		ReadTimeout:  app_conf.Recion_timeout_read,
		PoolTimeout:  app_conf.Recion_timeout_pool,
	}
	if app_conf.Redicon_poolsize > 0 {
		options.PoolSize = app_conf.Redicon_poolsize
	}
	goredis = redis.NewClient(&options)
}

func _keepAlive() {
	if app_conf.Redicon_on {
		for {
			time.Sleep(3 * time.Second)
			ret, err := goredis.Ping(context.Background()).Result()
			if err != nil {
				log.Println("redis_out", ret, err)
				if app_conf.Recicon_panic_on_link_error {
					panic("redis_out")
				}
			}
		}
	}
}
