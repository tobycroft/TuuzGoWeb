package Captcha

import (
	"bytes"
	"image"
	"image/png"
	"log"
	"time"

	captcha "github.com/tobycroft/TuuzCaptcha"
	"main.go/tuuz/Calc"
	"main.go/tuuz/Redis"
)

// MaxCaptchaAttempts 是单个验证码在有效期内的最大尝试次数。
// 4 位数字只有 10000 种组合，不限制尝试次数就能被分布式 IP 爆破。
const MaxCaptchaAttempts = 5

const captchaTTL = 600 * time.Second

// newCaptcha 保持与旧实现一致的 4 位纯数字验证码和 128x64 图片尺寸。
// 字体由 TuuzCaptcha 通过 go:embed 内嵌，不再依赖外部 comic.ttf。
func newCaptcha(length int) *captcha.Captcha {
	c := captcha.New()
	c.Length = length
	c.CodeSet = "0123456789"
	c.ImageW = 128
	c.ImageH = 64
	return c
}

// generate 生成验证码，返回图片、明文和用于校验的 bcrypt hash。
func generate(length int) (image.Image, string, string, error) {
	c := newCaptcha(length)
	value, hash, err := c.Generate()
	if err != nil {
		return nil, "", "", err
	}
	data, err := c.Create(value)
	if err != nil {
		return nil, "", "", err
	}
	img, err := png.Decode(bytes.NewReader(data))
	if err != nil {
		return nil, "", "", err
	}
	return img, value, hash, nil
}

// Create 生成验证码图片与明文，不写入存储。保留旧签名供下游直接使用。
func Create(num int) (image.Image, string) {
	img, value, _, err := generate(num)
	if err != nil {
		log.Print(err)
		return nil, ""
	}
	return img, value
}

/*
Need Redis Support
*/
func AutoCreate() (image.Image, string) {
	num := Calc.Rand(10000000, 99999999)
	ident := Calc.Int2String(num)
	img, err := ManualCreate(4, ident)
	if err != nil {
		log.Print(err)
	}
	return img, ident
}

func ManualCreate(lon int, ident string) (image.Image, error) {
	img, _, hash, err := generate(lon)
	if err != nil {
		return nil, err
	}
	// 存 bcrypt hash 而不是明文，Redis 泄露也无法直接拿到验证码。
	if err := Redis.String_set(captchaKey(ident), hash, captchaTTL); err != nil {
		return img, err
	}
	_ = Redis.Del(captchaKey(ident) + ":fail")
	return img, nil
}

// AutoVerify 校验通过后立即作废验证码。bcrypt 校验本身是常量时间的，
// 失败计数用于兜住 4 位数字的分布式爆破。
func AutoVerify(ident string, cap_string string) bool {
	key := captchaKey(ident)
	hash, err := Redis.String_get(key)
	if err != nil || hash == "" {
		return false
	}
	if !captcha.New().Check(cap_string, hash) {
		failKey := key + ":fail"
		n, err := Redis.String_int64_incr(failKey, 1)
		if err == nil {
			_ = Redis.Expire(failKey, captchaTTL)
			if n >= MaxCaptchaAttempts {
				_ = Redis.Del(key)
				_ = Redis.Del(failKey)
			}
		}
		return false
	}
	if err := Redis.Del(key); err != nil {
		log.Print(err)
	}
	_ = Redis.Del(key + ":fail")
	return true
}

func captchaKey(ident string) string {
	return "__captcha__" + Calc.Md5(ident)
}
