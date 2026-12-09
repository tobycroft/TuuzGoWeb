package BaseController

import (
	"crypto/subtle"
	"net/http"

	"github.com/gin-gonic/gin"
	"main.go/common/BaseModel/TokenModel"
	"main.go/config/app_conf"
	"main.go/tuuz/Input"
	"main.go/tuuz/RET"
)

func LoginedController() gin.HandlerFunc {
	return func(c *gin.Context) {
		header_handler(c)
		if c.Request.Method == http.MethodOptions {
			c.AbortWithStatus(http.StatusNoContent)
			return
		}

		var uid, token string
		var ok bool
		if app_conf.HeaderAuthMode {
			ok, uid, token = header_auth(c)
		} else {
			ok, uid, token = post_auth(c)
		}
		if !ok {
			c.Abort()
			return
		}

		if !tokenValid(c, uid, token) {
			RET.Fail(c, -1, "Auth_fail", "未登录")
			c.Abort()
			return
		}
		c.Next()
	}
}

func post_auth(c *gin.Context) (ok bool, uid string, token string) {
	uid, ok = c.GetPostForm("uid")
	if !ok || uid == "" {
		c.JSON(RET.Ret_fail(-1, nil, "POST-[uid]"))
		return false, "", ""
	}
	token, ok = c.GetPostForm("token")
	if !ok || token == "" {
		c.JSON(RET.Ret_fail(-1, nil, "POST-[token]"))
		return false, "", ""
	}
	return true, uid, token
}

func tokenValid(c *gin.Context, uid, token string) bool {
	if devBypass(c) {
		return true
	}
	return len(TokenModel.Api_find(uid, token)) > 0
}

// devBypass 只在 TestMode 打开且 Debug 非空时生效。Debug 现在是首次生成 conf.ini 时写入的随机值，
// 空的 Debug 一律不通过，避免历史上固定默认值 "tgw" 造成的静态后门。
func devBypass(c *gin.Context) bool {
	if !app_conf.TestMode || app_conf.Debug == "" {
		return false
	}
	debug := firstNonEmpty(c.GetHeader("debug"), c.PostForm("debug"), c.Query("debug"))
	return subtle.ConstantTimeCompare([]byte(debug), []byte(app_conf.Debug)) == 1
}

func LoginWSController() gin.HandlerFunc {
	return func(c *gin.Context) {
		header_handler(c)
		uid, ok := Input.Post("uid", c, false)
		if !ok {
			c.Abort()
			return
		}
		if wskeyMatches(c.GetPostForm("wskey")) {
			c.Next()
			return
		}
		token, ok := Input.Post("token", c, false)
		if !ok {
			c.Abort()
			return
		}
		if tokenValid(c, uid, token) {
			c.Next()
			return
		}
		RET.Fail(c, -1, "Auth_fail", "未登录")
		c.Abort()
	}
}

// wskeyMatches 只有配置了非空 WebsocketKey 才认这个凭据。
// 旧实现直接比较 ws == WebsocketKey，而 WebsocketKey 默认是空字符串，
// 于是 POST 一个空的 wskey 就能通过鉴权。
func wskeyMatches(wskey string, ok bool) bool {
	if !ok || app_conf.WebsocketKey == "" {
		return false
	}
	return subtle.ConstantTimeCompare([]byte(wskey), []byte(app_conf.WebsocketKey)) == 1
}

// WsAuth 校验 WebSocket 握手请求。浏览器无法给握手设置自定义 header，所以凭据也可以从 query 取。
func WsAuth(c *gin.Context) bool {
	header_handler(c)

	if wskeyMatches(c.GetHeader("wskey"), true) || wskeyMatches(c.Query("wskey"), true) {
		return true
	}

	uid := firstNonEmpty(c.GetHeader("uid"), c.Query("uid"))
	token := firstNonEmpty(c.GetHeader("token"), c.Query("token"))
	if uid != "" && token != "" && tokenValid(c, uid, token) {
		return true
	}

	RET.Fail(c, -1, "Auth_fail", "未登录")
	return false
}

func firstNonEmpty(vals ...string) string {
	for _, v := range vals {
		if v != "" {
			return v
		}
	}
	return ""
}
