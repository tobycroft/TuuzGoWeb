package controller

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"main.go/common/BaseController"
	"main.go/tuuz/Input"
	"main.go/tuuz/RET"
)

func IndexController(route *gin.RouterGroup) {
	route.GET("", index)
	route.POST("login", loginss)
	// 上传会把文件写到公开目录，必须鉴权；原实现裸奔，任何人都能写 32MB/次。
	route.POST("upload", BaseController.LoginedController(), upload)
	route.POST("json", login_json)
}

func index(c *gin.Context) {
	c.String(http.StatusOK, "index")
}

func loginss(c *gin.Context) {
	// 旧实现从 query 里取密码再原样写回响应体，密码会进 access log、Referer 和浏览器历史
	username, ok := Input.Post("username", c, true)
	if !ok {
		return
	}
	if _, ok := Input.Post("password", c, false); !ok {
		return
	}
	RET.Success(c, 0, gin.H{"username": username}, nil)
}

func upload(c *gin.Context) {
	file, ok := Input.Upload(c)
	if !ok {
		return
	}
	RET.Success(c, 0, file, nil)
}

type TokenRequest struct {
	Project string `json:"project" binding:"required"`
	Secret  string `json:"secret" binding:"required"`
}

func login_json(c *gin.Context) {
	var tk TokenRequest
	// 旧实现传的是值不是指针，绑定必然失败；而且失败后没有 return，会继续往下返回 success
	if err := c.ShouldBindWith(&tk, Input.JsonHS); err != nil {
		RET.Fail(c, 401, nil, "参数错误")
		return
	}
	RET.Success(c, 0, nil, "success")
}
