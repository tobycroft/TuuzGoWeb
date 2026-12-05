package Input

import (
	"bytes"
	"errors"
	"io"
	"net/http"
	"reflect"

	"github.com/bytedance/sonic"
	"github.com/gin-gonic/gin/binding"
)

// MaxJsonBodySize 是 JSON 请求体的大小上限。
// 旧实现直接 io.ReadAll 整个 body，一个几十 MB 的 POST 就能把进程内存打爆。
const MaxJsonBodySize = 1 << 20

var JsonHS = sonicJSONBinding{}

type sonicJSONBinding struct{}

func (sonicJSONBinding) Name() string {
	return "json"
}

func (sonicJSONBinding) Bind(req *http.Request, obj any) error {
	if obj == nil || reflect.ValueOf(obj).Kind() != reflect.Ptr {
		return errors.New("绑定目标必须是非 nil 指针")
	}
	if req.Body == nil {
		return errors.New("请求体为空")
	}

	req.Body = http.MaxBytesReader(nil, req.Body, MaxJsonBodySize)
	body, err := io.ReadAll(req.Body)
	if err != nil {
		return err
	}

	// 恢复 body（避免后续读取失败）
	req.Body = io.NopCloser(bytes.NewBuffer(body))

	if err := sonic.Unmarshal(body, obj); err != nil {
		return err
	}

	// 复用 Gin 的 validator
	return binding.Validator.ValidateStruct(obj)
}
