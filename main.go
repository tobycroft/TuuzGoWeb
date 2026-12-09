package main

import (
	"log"
	"os"
	"time"

	"github.com/gin-gonic/gin"
	"main.go/config/app_conf"
	"main.go/route"
)

func init() {
	time.Local = app_conf.TimeZone
	if !app_conf.TestMode {
		if err := os.MkdirAll("./log", 0755); err != nil {
			log.Fatalf("无法创建日志目录: %v", err)
		}
	}
}

func main() {
	gin.SetMode(gin.ReleaseMode)
	go route.MainWsRouter()

	mainroute := gin.Default()
	// 留空表示不信任任何转发头，ClientIP 直接取连接地址。
	// 原来的 0.0.0.0/0 会让任何人伪造 X-Forwarded-For，绕过基于 IP 的限流和审计。
	if err := mainroute.SetTrustedProxies(app_conf.TrustedProxies); err != nil {
		log.Fatalf("SetTrustedProxies: %v", err)
	}
	mainroute.SecureJsonPrefix(app_conf.SecureJsonPrefix)
	route.OnRoute(mainroute)

	addr := os.Getenv("TUUZ_LISTEN")
	if addr == "" {
		addr = ":80"
	}
	if err := mainroute.Run(addr); err != nil {
		log.Fatalf("监听 %s 失败: %v", addr, err)
	}
}
