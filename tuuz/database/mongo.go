package database

import (
	"log"
	"net"
	"net/url"
	"os"
	"time"

	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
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
	mongo_need = os.Getenv("MONGO_NEED")
	mongo_retry = os.Getenv("MONGO_RETRY")
	mongo_auth = os.Getenv("MONGO_AUTH")
	mongo_dbname = os.Getenv("MONGO_DBNAME")
	mongo_dbuser = os.Getenv("MONGO_DBUSER")
	mongo_dbpass = os.Getenv("MONGO_DBPASS")
	mongo_dbhost = os.Getenv("MONGO_DBHOST")
	mongo_dbport = os.Getenv("MONGO_DBPORT")
}

func _conn_mongo() {
	if mongo_need == "true" {
		var err error
		MongoDB, err = mongo.Connect(Mongoconfig())
		if err != nil {
			if mongo_retry == "true" {
				Log.Dbrr(err, "mongo not connect")
				time.Sleep(1)
				_conn_mongo()
			} else {
				log.Panic(err)
			}
		}
	}

}

func Mongoconfig() *options.ClientOptions {
	u := &url.URL{
		Scheme: "mongodb",
		Host:   net.JoinHostPort(mongo_dbhost, mongo_dbport),
	}
	if mongo_dbuser != "" || mongo_dbpass != "" {
		u.User = url.UserPassword(mongo_dbuser, mongo_dbpass)
	}
	if mongo_auth != "" {
		query := url.Values{}
		query.Set("authSource", mongo_auth)
		u.RawQuery = query.Encode()
	}
	return options.Client().ApplyURI(u.String())
}

var mongo_need string
var mongo_retry string
var mongo_auth string
var mongo_dbname string
var mongo_dbuser string
var mongo_dbpass string
var mongo_dbhost string
var mongo_dbport string
