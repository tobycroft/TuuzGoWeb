package controller

import (
	"image/png"

	"github.com/gin-gonic/gin"
	"main.go/tuuz/Base64"
	"main.go/tuuz/Captcha"
	"main.go/tuuz/Input"
	"main.go/tuuz/RET"
)

func LoginController(route *gin.RouterGroup) {
	route.POST("get_captcha", get_captcha)
	route.POST("get_captcha_64", get_captcha_64)
	route.POST("verify_captcha", verify_captcha)
}

func get_captcha(c *gin.Context) {
	ident, is := c.GetPostForm("ident")
	if is == false {
		c.String(400, "Ident")
		c.Abort()
		return
	}
	img, _ := Captcha.ManualCreate(4, ident)
	png.Encode(c.Writer, img)
}

func get_captcha_64(c *gin.Context) {
	img, ident := Captcha.AutoCreate()
	b64 := Base64.EncodePng(img)
	ret := make(map[string]string)
	ret["ident"] = ident
	ret["b64"] = b64
	RET.Success(c, 0, ret, nil)
}

func verify_captcha(c *gin.Context) {
	ident, is := c.GetPostForm("ident")
	if is == false {
		RET.Fail(c, 400, nil, "ident")
		return
	}
	verify, ok := Input.Post("verify", c, false)
	if !ok {
		return
	}
	bol := Captcha.AutoVerify(ident, verify)
	if bol == true {
		RET.Success(c, 0, nil, "验证成功")
	} else {
		RET.Fail(c, 400, nil, "验证失败")
	}
}
