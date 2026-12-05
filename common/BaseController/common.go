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

		// gin 默认不限制 x-www-form-urlencoded 的 body 大小。PostAny/PostArray/PostObject
		// 会把 form 字段里的字符串再 Unmarshal 成 map/slice，超大 body 会造成数倍内存放大。
		// multipart 上传走单独的 UploadMaxSize，这里放宽到该值以免提前截断。
		var limit int64 = app_conf.MaxRequestBodySize
		if strings.HasPrefix(strings.ToLower(c.ContentType()), "multipart/form-data") {
			limit = app_conf.UploadMaxSize
		}
		c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, limit)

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
