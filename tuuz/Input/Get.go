package Input

import (
	"github.com/gin-gonic/gin"
	"github.com/yangyin5127/go-xss"
	"main.go/tuuz/RET"
)

func Get(key string, c *gin.Context, need_xss bool) (string, bool) {
	in, ok := c.GetQuery(key)
	if !ok {
		c.JSON(RET.Ret_fail(400, key, "GET-["+key+"]"))
		c.Abort()
		return "", false
	}
	if need_xss {
		// 旧实现用 template.JSEscapeString，那是 JS 字符串转义，
		// 放进 HTML 上下文挡不住 <script>。
		return xss.FilterXSS(in, xss.NewDefaultXssOption()), true
	}
	return in, true
}

func GetBool(key string, c *gin.Context) (bool, bool) {
	in, ok := c.GetQuery(key)
	if !ok {
		c.JSON(RET.Ret_fail(400, key, "GET-["+key+"]"))
		c.Abort()
		return false, false
	}
	switch in {
	case "1", "true":
		return true, true
	case "0", "false":
		return false, true
	default:
		c.JSON(RET.Ret_fail(407, key+" should be Boolean", key+" should be Boolean"))
		c.Abort()
		return false, false
	}
}
