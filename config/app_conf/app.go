package app_conf

import (
	"os"
	"strings"

	_ "main.go/tuuz/ConfEnv"
)

var Project = "tuuzgoweb"
var Debug = "tgw"
var TestMode = false
var AppMode = "debug"
var WebsocketKey = ""
var CorsAllowedOrigins []string

func init() {
	_ready()
}

func _ready() {
	if value := os.Getenv("APP_PROJECT"); value != "" {
		Project = value
	}
	if value := os.Getenv("APP_DEBUG"); value != "" {
		Debug = value
	}
	TestMode = os.Getenv("APP_TEST_MODE") == "true"
	if value := os.Getenv("APP_MODE"); value != "" {
		AppMode = value
	}
	if value := os.Getenv("APP_WEBSOCKET_KEY"); value != "" {
		WebsocketKey = value
	}
	CorsAllowedOrigins = nil
	for _, origin := range strings.Split(os.Getenv("APP_CORS_ALLOWED_ORIGINS"), ",") {
		if origin = strings.TrimSpace(origin); origin != "" {
			CorsAllowedOrigins = append(CorsAllowedOrigins, origin)
		}
	}
}
