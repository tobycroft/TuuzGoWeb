package BaseController

import (
	"strings"

	"github.com/gin-gonic/gin"
	"main.go/config/app_conf"
	"main.go/tuuz/RET"
)

func header_handler(c *gin.Context) {
	// 只对白名单内的 Origin 回填 CORS 头。原先把客户端传来的 Origin 原样反射回去，
	// 再配上 Allow-Credentials，等于允许任意站点带凭据读取已登录接口的响应。
	if origin := c.Request.Header.Get("Origin"); origin != "" && originAllowed(origin) {
		c.Header("Access-Control-Allow-Origin", origin)
		c.Header("Vary", "Origin")
		c.Header("Access-Control-Allow-Credentials", "true")
		c.Header("Access-Control-Allow-Headers", "Content-Type, Authorization, uid, token, debug")
		c.Header("Access-Control-Allow-Methods", "GET, POST, PATCH, PUT, DELETE, OPTIONS")
		c.Header("Access-Control-Max-Age", "3600")
	}

	c.Header("X-Content-Type-Options", "nosniff")
	c.Header("X-Frame-Options", "DENY")
	c.Header("Referrer-Policy", "no-referrer")
	c.Header("Content-Security-Policy", "default-src 'none'; frame-ancestors 'none'")
	if c.Request.TLS != nil {
		c.Header("Strict-Transport-Security", "max-age=31536000; includeSubDomains")
	}
}

func originAllowed(origin string) bool {
	for _, allowed := range app_conf.AllowOrigins {
		if strings.EqualFold(allowed, origin) {
			return true
		}
	}
	return false
}

func header_auth(c *gin.Context) (ok bool, uid string, token string) {
	uid = c.GetHeader("uid")
	if uid == "" {
		c.JSON(RET.Ret_fail(-1, nil, "Header-[uid]"))
		return false, "", ""
	}
	token = c.GetHeader("token")
	if token == "" {
		c.JSON(RET.Ret_fail(-1, nil, "Header-[token]"))
		return false, "", ""
	}
	return true, uid, token
}
