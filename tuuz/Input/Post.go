package Input

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/bytedance/sonic"
	"github.com/gin-gonic/gin"
	"github.com/shopspring/decimal"
	"github.com/yangyin5127/go-xss"
	"main.go/config/app_conf"
	"main.go/tuuz/Array"
	"main.go/tuuz/Calc"
	"main.go/tuuz/Date"
	"main.go/tuuz/RET"
	"main.go/tuuz/Vali"
)

func Post(key string, c *gin.Context, need_xss bool) (string, bool) {
	in, ok := c.GetPostForm(key)
	if !ok {
		c.JSON(RET.Ret_fail(400, key, "POST-["+key+"]"))
		c.Abort()
		return "", false
	}
	return maybeXss(in, need_xss), true
}

func PostNull(key string, c *gin.Context, need_xss bool) (string, bool) {
	in, ok := c.GetPostForm(key)
	if !ok {
		return "", true
	}
	return maybeXss(in, need_xss), true
}

func PostNullWithLength(key string, max_length int, c *gin.Context, need_xss bool) (string, bool) {
	in, ok := c.GetPostForm(key)
	if !ok {
		return "", true
	}
	if err := Vali.Length(in, 0, max_length); err != nil {
		c.JSON(RET.Ret_fail(407, nil, key+" length invalid"))
		c.Abort()
		return "", false
	}
	return maybeXss(in, need_xss), true
}

func PostPhone(key string, length int, c *gin.Context) (string, bool) {
	in, ok := c.GetPostForm(key)
	if !ok {
		c.JSON(RET.Ret_fail(400, key, "POST-["+key+"]"))
		c.Abort()
		return "", false
	}
	ret, err := decimal.NewFromString(in)
	if err != nil {
		c.JSON(RET.Ret_fail(407, key+" should only be numbers", key+" should only be numbers"))
		c.Abort()
		return "", false
	}
	if err = Vali.Length(ret.String(), length, length); err != nil {
		c.JSON(RET.Ret_fail(407, nil, key+" length invalid"))
		c.Abort()
		return "", false
	}
	return ret.String(), true
}

func PostDate(key string, c *gin.Context) (time.Time, bool) {
	return PostDateTime(key, c)
}

func PostDateTime(key string, c *gin.Context) (time.Time, bool) {
	in, ok := c.GetPostForm(key)
	if !ok {
		c.JSON(RET.Ret_fail(400, key, "POST-["+key+"]"))
		c.Abort()
		return time.Time{}, false
	}
	datetime, err := Date.Date_time_parser(in, nil)
	if err != nil {
		c.JSON(RET.Ret_fail(407, nil, key+" should only be a Date(+Time) or RFC3339"))
		c.Abort()
		return time.Time{}, false
	}
	return datetime, true
}

func PostTime(key string, c *gin.Context) (time.Time, bool) {
	in, ok := PostInt64(key, c)
	if !ok {
		return time.Time{}, false
	}
	return time.Unix(in, 0), true
}

func PostLength(key string, min, max int, c *gin.Context, need_xss bool) (string, bool) {
	in, ok := c.GetPostForm(key)
	if !ok {
		c.JSON(RET.Ret_fail(400, key, "POST-["+key+"]"))
		c.Abort()
		return "", false
	}
	if err := Vali.Length(in, min, max); err != nil {
		c.JSON(RET.Ret_fail(407, nil, key+" length invalid"))
		c.Abort()
		return "", false
	}
	return maybeXss(in, need_xss), true
}

func PostInt(key string, c *gin.Context) (int, bool) {
	in, ok := c.GetPostForm(key)
	if !ok {
		c.JSON(RET.Ret_fail(400, key, "POST-["+key+"]"))
		c.Abort()
		return 0, false
	}
	i, err := Calc.String2Int(in)
	if err != nil {
		c.JSON(RET.Ret_fail(407, nil, key+" should be int"))
		c.Abort()
		return 0, false
	}
	return i, true
}

func PostInt64(key string, c *gin.Context) (int64, bool) {
	in, ok := c.GetPostForm(key)
	if !ok {
		c.JSON(RET.Ret_fail(400, key, "POST-["+key+"]"))
		c.Abort()
		return 0, false
	}
	i, err := Calc.String2Int64(in)
	if err != nil {
		c.JSON(RET.Ret_fail(407, nil, key+" should be int64"))
		c.Abort()
		return 0, false
	}
	return i, true
}

func PostInt64Range(key string, c *gin.Context, min, max int64) (int64, bool) {
	i, ok := PostInt64(key, c)
	if !ok {
		return 0, false
	}
	if i < min {
		c.JSON(RET.Ret_fail(407, nil, key+" should be greater than"+Calc.Any2String(min)))
		c.Abort()
		return 0, false
	}
	if i > max {
		c.JSON(RET.Ret_fail(407, nil, key+" should be less than"+Calc.Any2String(max)))
		c.Abort()
		return 0, false
	}
	return i, true
}

func PostFloat64(key string, c *gin.Context) (float64, bool) {
	in, ok := c.GetPostForm(key)
	if !ok {
		c.JSON(RET.Ret_fail(400, key, "POST-["+key+"]"))
		c.Abort()
		return 0, false
	}
	i, err := Calc.String2Float64(in)
	if err != nil {
		c.JSON(RET.Ret_fail(407, nil, key+" should be float64"))
		c.Abort()
		return 0, false
	}
	return i, true
}

func PostDecimal(key string, c *gin.Context) (decimal.Decimal, bool) {
	in, ok := c.GetPostForm(key)
	if !ok {
		c.JSON(RET.Ret_fail(400, key, "POST-["+key+"]"))
		c.Abort()
		return decimal.Zero, false
	}
	ret, err := decimal.NewFromString(in)
	if err != nil {
		c.JSON(RET.Ret_fail(407, nil, key+" should be a Number"))
		c.Abort()
		return decimal.Zero, false
	}
	return ret, true
}

func PostBool(key string, c *gin.Context) (bool, bool) {
	in, ok := c.GetPostForm(key)
	if !ok {
		c.JSON(RET.Ret_fail(400, key, "POST-["+key+"]"))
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

func PostArray[T int | string | int64 | float64 | interface{}](key string, c *gin.Context) ([]T, bool) {
	in, ok := c.GetPostForm(key)
	if !ok {
		c.JSON(RET.Ret_fail(400, key, "POST-["+key+"]"))
		c.Abort()
		return nil, false
	}
	var arr []T
	if err := sonic.UnmarshalString(in, &arr); err != nil {
		c.JSON(RET.Ret_fail(407, nil, key+" should be a Json-Array"))
		c.Abort()
		return nil, false
	}
	return arr, true
}

func PostObject[K int | string | int64 | float64, T int | string | int64 | float64 | any](key string, c *gin.Context) (map[K]T, bool) {
	in, ok := c.GetPostForm(key)
	if !ok {
		c.JSON(RET.Ret_fail(400, key, "POST-["+key+"]"))
		c.Abort()
		return nil, false
	}
	var arr map[K]T
	if err := sonic.UnmarshalString(in, &arr); err != nil {
		c.JSON(RET.Ret_fail(407, nil, key+" should be a Json-Object"))
		c.Abort()
		return nil, false
	}
	return arr, true
}

func PostArrayObject[T int | string | int64 | float64 | interface{}](key string, c *gin.Context) ([]map[string]T, bool) {
	in, ok := c.GetPostForm(key)
	if !ok {
		c.JSON(RET.Ret_fail(400, key, "POST-["+key+"]"))
		c.Abort()
		return nil, false
	}
	var arr []map[string]T
	if err := sonic.UnmarshalString(in, &arr); err != nil {
		c.JSON(RET.Ret_fail(407, nil, key+" should be a Json-ArrayObject"))
		c.Abort()
		return nil, false
	}
	return arr, true
}

func PostAny(key string, c *gin.Context, AnyType interface{}) bool {
	in, ok := c.GetPostForm(key)
	if !ok {
		c.JSON(RET.Ret_fail(400, key, "POST-["+key+"]"))
		c.Abort()
		return false
	}
	if err := sonic.UnmarshalString(in, &AnyType); err != nil {
		c.JSON(RET.Ret_fail(407, nil, key+" should be a Json-AnyType"))
		c.Abort()
		return false
	}
	return true
}

// PostLimitPage 读取分页参数。limit 必须落在 [1, app_conf.MaxPageLimit] 内，
// 否则 limit=100000000 这样的请求会直接触发全表扫描。
func PostLimitPage(c *gin.Context) (int, int, error) {
	limit, ok := PostInt("limit", c)
	if !ok {
		return 0, 0, errors.New("limit")
	}
	if limit < 1 || limit > app_conf.MaxPageLimit {
		c.JSON(RET.Ret_fail(407, nil, "limit should be between 1 and "+Calc.Any2String(app_conf.MaxPageLimit)))
		c.Abort()
		return 0, 0, errors.New("limit")
	}

	page, ok := PostInt("page", c)
	if !ok {
		return 0, 0, errors.New("page")
	}
	if page < 1 {
		c.JSON(RET.Ret_fail(407, nil, "page should be greater than 0"))
		c.Abort()
		return 0, 0, errors.New("page")
	}
	return limit, page, nil
}

func PostIn(key string, c *gin.Context, str_slices []string) (string, bool) {
	in, ok := c.GetPostForm(key)
	if !ok {
		c.JSON(RET.Ret_fail(400, key, "POST-["+key+"]"))
		c.Abort()
		return "", false
	}
	if !Array.InArray(in, str_slices) {
		c.JSON(RET.Ret_fail(407, key+" 's data should in ["+strings.Join(str_slices, ",")+"]", key+" 's data should in ["+strings.Join(str_slices, ",")+"]"))
		c.Abort()
		return in, false
	}
	return in, true
}

func PostLike(key string, c *gin.Context, like string) (string, bool) {
	in, ok := c.GetPostForm(key)
	if !ok {
		c.JSON(RET.Ret_fail(400, key, "POST-["+key+"]"))
		c.Abort()
		return "", false
	}
	if !strings.Contains(in, like) {
		c.JSON(RET.Ret_fail(407, key+" 's data should contain with"+like+"]", key+" 's data should contain with"+like+"]"))
		c.Abort()
		return "", false
	}
	return maybeXss(in, true), true
}

func PostLikeIn(key string, c *gin.Context, like_all []string) (string, bool) {
	in, ok := c.GetPostForm(key)
	if !ok {
		c.JSON(RET.Ret_fail(400, key, "POST-["+key+"]"))
		c.Abort()
		return "", false
	}
	for _, s := range like_all {
		if !strings.Contains(in, s) {
			c.JSON(RET.Ret_fail(407, key+" 's data should like in ["+strings.Join(like_all, ",")+"]", key+" 's data should like in ["+strings.Join(like_all, ",")+"]"))
			c.Abort()
			return in, false
		}
	}
	return in, true
}

func PostLikeHave(key string, c *gin.Context, like_have []string) (string, bool) {
	in, ok := c.GetPostForm(key)
	if !ok {
		c.JSON(RET.Ret_fail(400, key, "POST-["+key+"]"))
		c.Abort()
		return "", false
	}
	for _, s := range like_have {
		if strings.Contains(in, s) {
			return in, true
		}
	}
	c.JSON(RET.Ret_fail(407, key+" 's data should in ["+strings.Join(like_have, ",")+"]", key+" 's data should in ["+strings.Join(like_have, ",")+"]"))
	c.Abort()
	return in, false
}

// maybeXss 统一做 XSS 过滤。旧实现会先用 strconv.Unquote 解一遍，
// 含引号、反斜杠、换行的正常输入会被破坏甚至改写。
func maybeXss(in string, need_xss bool) string {
	if !need_xss {
		return in
	}
	return xss.FilterXSS(in, xss.NewDefaultXssOption())
}

type File struct {
	Path     string
	FileName string
	Size     int64
	Sha256   string
	Mime     string
	Ext      string
}

// 嗅探出来属于这些类型的内容一律拒绝，即使扩展名在白名单里。
// FileSavePath 通常会被静态服务器直接托管，可渲染的内容等于存储型 XSS。
var dangerousContentTypes = map[string]bool{
	"text/html":               true,
	"text/xml":                true,
	"application/xml":         true,
	"image/svg+xml":           true,
	"text/javascript":         true,
	"application/javascript":  true,
	"application/x-httpd-php": true,
	"application/x-sh":        true,
	"text/plain":              true,
}

// Upload 与 SUpload 共用同一套校验逻辑，避免静默版本成为绕过白名单的后门。
func Upload(c *gin.Context) (File, bool) {
	return upload(c)
}

func upload(c *gin.Context) (File, bool) {
	if c.Request.ContentLength > app_conf.UploadMaxSize {
		uploadFail(c, 413, "File Too Large")
		return File{}, false
	}
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, app_conf.UploadMaxSize)

	file, err := c.FormFile("file")
	if err != nil {
		uploadFail(c, 400, "File Upload Error")
		return File{}, false
	}

	ext := strings.ToLower(filepath.Ext(file.Filename))
	if !extAllowed(ext) {
		uploadFail(c, 407, "File Type Not Allowed")
		return File{}, false
	}

	temp_file, err := file.Open()
	if err != nil {
		uploadFail(c, 406, "File Open Error")
		return File{}, false
	}
	// 旧实现把 defer 写在错误检查之前，file.Open 失败时 temp_file 是 nil，deferred 调用直接 panic
	defer temp_file.Close()

	head := make([]byte, 512)
	n, err := io.ReadFull(temp_file, head)
	if err != nil && err != io.EOF && err != io.ErrUnexpectedEOF {
		uploadFail(c, 406, "File Read Error")
		return File{}, false
	}
	// 用嗅探出的类型而不是客户端在 multipart header 里声明的类型
	mime := http.DetectContentType(head[:n])
	if dangerousContentTypes[mime] {
		uploadFail(c, 407, "File Content Not Allowed")
		return File{}, false
	}
	if _, err := temp_file.Seek(0, io.SeekStart); err != nil {
		uploadFail(c, 406, "File Read Error")
		return File{}, false
	}

	file_hash := sha256.New()
	if _, err := io.Copy(file_hash, temp_file); err != nil {
		uploadFail(c, 303, "File Hash Error")
		return File{}, false
	}

	var path string
	if app_conf.FilePathCreateByDay {
		path = app_conf.FileSavePath + "/" + Date.TodayCombine() + "/"
	} else if app_conf.FilePathCreateByDate {
		path = app_conf.FileSavePath + "/" + Date.ThisMonthCombine() + "/"
	} else {
		path = app_conf.FileSavePath + "/"
	}
	if err = pathmake(path); err != nil {
		uploadFail(c, 500, "Create Path Fail")
		return File{}, false
	}

	filename := filepath.Base(file.Filename)
	if app_conf.FileNameSecurity {
		filename = Calc.Md5(filename)
	} else {
		filename = sanitizeFileName(filename)
	}

	if err = c.SaveUploadedFile(file, path+filename+ext); err != nil {
		uploadFail(c, 500, "File Saved Fail")
		return File{}, false
	}

	return File{
		Path:     path + filename,
		FileName: filename,
		Size:     file.Size,
		Sha256:   hex.EncodeToString(file_hash.Sum(nil)),
		Mime:     mime,
		Ext:      ext,
	}, true
}

func uploadFail(c *gin.Context, code int, echo string) {
	c.JSON(RET.Ret_fail(code, nil, echo))
	c.Abort()
}

func extAllowed(ext string) bool {
	for _, allowed := range app_conf.UploadAllowExts {
		if allowed == ext {
			return true
		}
	}
	return false
}

func sanitizeFileName(name string) string {
	return strings.Map(func(r rune) rune {
		switch {
		case r >= 'a' && r <= 'z', r >= 'A' && r <= 'Z', r >= '0' && r <= '9':
			return r
		case r == '.', r == '-', r == '_':
			return r
		default:
			return '_'
		}
	}, name)
}

func pathmake(path string) error {
	_, err := os.Stat(path)
	if err == nil {
		return nil
	}
	if os.IsNotExist(err) {
		// 原实现用 os.ModePerm(0777)，同机其他用户可读写上传目录。
		return os.MkdirAll(path, 0750)
	}
	return err
}
