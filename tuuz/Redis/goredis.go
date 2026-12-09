package Redis

import (
	"context"
	"log"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/Unknwon/goconfig"
	"github.com/redis/go-redis/v9"
	"main.go/config/app_conf"
	"main.go/tuuz/Calc"
	"main.go/tuuz/ConfEnv"
)

const confFile = "conf.ini"

var goredis *redis.Client

func init() {
	_ready()
	_conn()
	newLimitter()
	go _keepAlive()
}

func _ready() {
	for attempt := 0; attempt < 3; attempt++ {
		cfg, err := goconfig.LoadConfigFile(confFile)
		if err != nil {
			cfg, _ = goconfig.LoadFromReader(strings.NewReader(""))
		}

		value, err := cfg.GetSection("redis")
		if err != nil {
			cfg.SetValue("redis", "address", "")
			cfg.SetValue("redis", "port", app_conf.Redicon_port)
			cfg.SetValue("redis", "username", app_conf.Redicon_username)
			cfg.SetValue("redis", "password", app_conf.Redicon_password)
			cfg.SetValue("redis", "db", "0")
			if err := saveConf(cfg); err != nil {
				log.Fatalf("无法写入 %s: %v", confFile, err)
			}
			continue
		}

		// ThinkPHP 兼容：REDIS_HOST / REDIS_SELECT / REDIS_TIMEOUT
		address := ConfEnv.Or(value["address"], "REDIS_ADDRESS")
		if address == "" {
			address = os.Getenv("REDIS_HOST")
		}
		app_conf.Redicon_address = address
		app_conf.Redicon_port = ConfEnv.Or(value["port"], "REDIS_PORT")
		app_conf.Redicon_username = ConfEnv.Or(value["username"], "REDIS_USERNAME")
		app_conf.Redicon_password = ConfEnv.Or(value["password"], "REDIS_PASSWORD")
		rdb_str := ConfEnv.Or(value["db"], "REDIS_DB")
		if rdb_str == "" {
			rdb_str = os.Getenv("REDIS_SELECT")
		}
		if rdb, err := Calc.Any2Int_2(rdb_str); err == nil {
			app_conf.Recion_db = rdb
		}
		if t, err := strconv.Atoi(os.Getenv("REDIS_TIMEOUT")); err == nil && t > 0 {
			app_conf.Redicon_timeout_dial = time.Duration(t) * time.Second
		}
		if app_conf.Redicon_address != "" && app_conf.Redicon_port != "" {
			app_conf.Redicon_on = true
		}
		return
	}
	log.Fatalf("%s 的 [redis] 段无法初始化", confFile)
}

func saveConf(cfg *goconfig.ConfigFile) error {
	if err := goconfig.SaveConfigFile(cfg, confFile); err != nil {
		return err
	}
	return os.Chmod(confFile, 0600)
}

func _conn() {
	if !app_conf.Redicon_on {
		return
	}
	options := redis.Options{
		Addr:         app_conf.Redicon_address + ":" + app_conf.Redicon_port,
		Username:     app_conf.Redicon_username,
		Password:     app_conf.Redicon_password,
		Network:      app_conf.Redicon_proto,
		DB:           app_conf.Recion_db,
		MinIdleConns: app_conf.Redicon_MinIdleConn,
		DialTimeout:  app_conf.Redicon_timeout_dial,
		WriteTimeout: app_conf.Recion_timeout_write,
		ReadTimeout:  app_conf.Recion_timeout_read,
		PoolTimeout:  app_conf.Recion_timeout_pool,
	}
	if app_conf.Redicon_poolsize > 0 {
		options.PoolSize = app_conf.Redicon_poolsize
	}
	goredis = redis.NewClient(&options)
}

// ready 供各命令函数在调用前判断客户端是否可用。
// Redis 未启用时 goredis 为 nil，直接调用方法会 nil panic。
func ready() bool {
	return goredis != nil
}

// _keepAlive 只探测并记录连接状态。旧实现在探测失败时 panic，
// 而这个 goroutine 里的 panic 是 gin.Recovery 捕获不到的，一次 Redis 抖动就会让整站 502。
// go-redis 自己会重连，这里不需要额外干预。
func _keepAlive() {
	if !app_conf.Redicon_on {
		return
	}

	ticker := time.NewTicker(3 * time.Second)
	defer ticker.Stop()

	for range ticker.C {
		if err := goredis.Ping(context.Background()).Err(); err != nil {
			log.Println("redis_out", err)
		}
	}
}
