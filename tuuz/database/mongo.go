package database

import (
	"log"
	"net/url"
	"strings"
	"time"

	"github.com/Unknwon/goconfig"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
	"main.go/tuuz/ConfEnv"
	"main.go/tuuz/Log"
)

var MongoDB *mongo.Client

func init() {
	_ready_mongo()
	_conn_mongo()
}

func NewOrm() *mongo.Database {
	return MongoDB.Database(mongo_dbname)
}

func _ready_mongo() {
	for attempt := 0; attempt < 3; attempt++ {
		cfg, err := goconfig.LoadConfigFile(confFile)
		if err != nil {
			cfg, _ = goconfig.LoadFromReader(strings.NewReader(""))
		}

		value, err := cfg.GetSection("mongo")
		if err != nil {
			cfg.SetValue("mongo", "need", "false")
			cfg.SetValue("mongo", "retry", "false")
			cfg.SetValue("mongo", "dbauth", "")
			cfg.SetValue("mongo", "dbname", "")
			cfg.SetValue("mongo", "dbuser", "")
			cfg.SetValue("mongo", "dbpass", "")
			cfg.SetValue("mongo", "dbhost", "")
			cfg.SetValue("mongo", "dbport", "")
			if err := saveConf(cfg); err != nil {
				log.Fatalf("无法写入 %s: %v", confFile, err)
			}
			continue
		}

		mongo_need = ConfEnv.Or(value["need"], "MONGO_NEED")
		mongo_retry = ConfEnv.Or(value["retry"], "MONGO_RETRY")
		mongo_auth = ConfEnv.Or(value["dbauth"], "MONGO_AUTH")
		mongo_dbname = ConfEnv.Or(value["dbname"], "MONGO_DBNAME")
		mongo_dbuser = ConfEnv.Or(value["dbuser"], "MONGO_DBUSER")
		mongo_dbpass = ConfEnv.Or(value["dbpass"], "MONGO_DBPASS")
		mongo_dbhost = ConfEnv.Or(value["dbhost"], "MONGO_DBHOST")
		mongo_dbport = ConfEnv.Or(value["dbport"], "MONGO_DBPORT")
		return
	}
	log.Fatalf("%s 的 [mongo] 段无法初始化", confFile)
}

func _conn_mongo() {
	if mongo_need != "true" {
		return
	}

	for {
		var err error
		MongoDB, err = mongo.Connect(Mongoconfig())
		if err == nil {
			return
		}
		if mongo_retry != "true" {
			log.Panic(err)
		}
		// 旧实现在这里调的是 MySQL 的 _conn()，重试完全走错了分支
		Log.Dbrr(err, "mongo not connect")
		time.Sleep(5 * time.Second)
	}
}

func Mongoconfig() *options.ClientOptions {
	var conf options.ClientOptions

	uri := "mongodb://"
	if mongo_dbuser != "" {
		// 口令里的 @ : / 会破坏连接串，必须做百分号编码
		uri += url.UserPassword(mongo_dbuser, mongo_dbpass).String() + "@"
	}
	uri += mongo_dbhost + ":" + mongo_dbport + "/?authSource=" + url.QueryEscape(mongo_auth)

	conf.ApplyURI(uri)
	return &conf
}

var mongo_need string
var mongo_retry string
var mongo_auth string
var mongo_dbname string
var mongo_dbuser string
var mongo_dbpass string
var mongo_dbhost string
var mongo_dbport string
