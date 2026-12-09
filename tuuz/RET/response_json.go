package RET

import (
	"github.com/bytedance/sonic"
	"github.com/gin-gonic/gin"
	"main.go/config/app_conf"
	"strings"
)

var (
	jsonContentType      = []string{"application/json; charset=utf-8"}
	jsonpContentType     = []string{"application/javascript; charset=utf-8"}
	jsonASCIIContentType = []string{"application/json"}
)

func json(c *gin.Context, retCodePointer *int, retJsonPointer any) {
	writeContentType(c.Writer, jsonContentType)
	body, err := sonic.MarshalString(&retJsonPointer)
	if err != nil {
		c.Writer.WriteHeader(500)
		c.Writer.WriteString("RetData-Marshal-Error")
		return
	}
	c.Writer.WriteHeader(*retCodePointer)
	c.Writer.WriteString(body)
}

func secure_json(c *gin.Context, retCodePointer *int, retJsonPointer any) {
	writeContentType(c.Writer, jsonContentType)
	body, err := sonic.MarshalString(&retJsonPointer)
	if err != nil {
		c.Writer.WriteHeader(500)
		c.Writer.WriteString("RetData-Marshal-Error")
		return
	}

	// 必须先写状态码再写 body。原实现先 WriteString，net/http 会在首次 Write 时
	// 隐式发出 200，随后的 WriteHeader 被忽略，安全响应的状态码永远是 200。
	c.Writer.WriteHeader(*retCodePointer)
	if strings.HasPrefix(body, "[") && strings.HasSuffix(body, "]") {
		if _, err = c.Writer.WriteString(app_conf.SecureJsonPrefix); err != nil {
			return
		}
	}
	c.Writer.WriteString(body)
}
