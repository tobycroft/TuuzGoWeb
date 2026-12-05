package Input

import (
	"github.com/gin-gonic/gin"
	"github.com/yangyin5127/go-xss"
	"main.go/tuuz/RET"
)

// Combi 依次从 POST body 和 query 里取值。
// 旧实现收了 need_xss 参数但函数体完全没用它，调用方以为做了过滤，实际原样返回。
func Combi(key string, c *gin.Context, need_xss bool) (string, bool) {
	in, ok := c.GetPostForm(key)
	if !ok {
		in, ok = c.GetQuery(key)
		if !ok {
			c.JSON(RET.Ret_fail(400, key, key))
			c.Abort()
			return "", false
		}
	}

	if need_xss {
		return xss.FilterXSS(in, xss.NewDefaultXssOption()), true
	}
	return in, true
}
