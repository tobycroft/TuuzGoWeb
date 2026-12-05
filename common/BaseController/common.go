package BaseController

import (
	"net/http"
	"strings"
	"time"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"main.go/config/app_conf"
)

func CommonController() gin.HandlerFunc {
	return func(c *gin.Context) {
		header_handler(c)
		if c.Request.Method == http.MethodOptions {
			c.AbortWithStatus(http.StatusNoContent)
			return
		}
		c.Next()
	}
}

func CorsController() gin.HandlerFunc {
	allowed := make(map[string]bool, len(app_conf.AllowOrigins))
	for _, o := range app_conf.AllowOrigins {
		allowed[strings.ToLower(o)] = true
	}

	return cors.New(cors.Config{
		AllowMethods:     []string{"POST", "GET", "OPTIONS", "PUT", "PATCH", "DELETE"},
		AllowHeaders:     []string{"Content-Type", "Authorization", "uid", "token"},
		ExposeHeaders:    []string{"Content-Length"},
		AllowCredentials: true,
		MaxAge:           12 * time.Hour,
		// 用 AllowOriginFunc 而不是 AllowOrigins：白名单为空时 gin-contrib/cors 会 panic，
		// 而空白名单正是我们想要的默认行为（拒绝一切跨域）。
		AllowOriginFunc: func(origin string) bool {
			return allowed[strings.ToLower(origin)]
		},
	})
}
