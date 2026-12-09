package route

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"main.go/common/BaseController"
	v1 "main.go/route/v1"
	Net "main.go/tuuz/Net"
)

func OnRoute(router *gin.Engine) {
	// 安全响应头、CORS 与限流必须在这里挂载：控制器里的 header_handler 以前从未被调用，
	// 导致 CSP/HSTS 等修复实际不生效。
	router.Use(BaseController.CommonController())
	router.Use(BaseController.RateLimitController())

	ManRoute(router)
	// WebSocket 握手只可能是 GET。
	router.GET("/", func(c *gin.Context) {
		if !BaseController.WsAuth(c) {
			return
		}
		ws := Net.WsServer{}
		ws.NewServer(c.Writer, c.Request, c.Writer.Header())
	})
	version1 := router.Group("/v1")
	{
		version1.Use(gin.Recovery())
		version1.GET("/", func(context *gin.Context) {
			context.String(http.StatusOK, version1.BasePath())
		})
		index := version1.Group("index")
		{
			v1.IndexRouter(index)
		}
	}
}
