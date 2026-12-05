package Captcha

import (
	"crypto/subtle"
	"image"
	"image/color"
	"log"
	"time"

	"github.com/afocus/captcha"
	"main.go/tuuz/Calc"
	"main.go/tuuz/Redis"
)

func Create(num int) (image.Image, string) {
	c := captcha.New()
	c.SetFont("comic.ttf")
	c.SetSize(128, 64)
	c.SetDisturbance(captcha.MEDIUM)
	c.SetFrontColor(color.RGBA{255, 255, 255, 255})
	c.SetBkgColor(color.RGBA{255, 0, 0, 255}, color.RGBA{0, 0, 255, 255}, color.RGBA{0, 153, 0, 255})
	return c.Create(num, captcha.NUM)
}

// MaxCaptchaAttempts 是单个验证码在有效期内的最大尝试次数。
// 4 位数字只有 10000 种组合，不限制尝试次数就能被分布式 IP 爆破。
const MaxCaptchaAttempts = 5

/*
Need Redis Support
*/
func AutoCreate() (image.Image, string) {
	num := Calc.Rand(10000000, 99999999)
	img, err := ManualCreate(4, Calc.Int2String(num))
	if err != nil {
		log.Print(err)
	}
	return img, Calc.Int2String(num)
}

func ManualCreate(lon int, ident string) (image.Image, error) {
	img, str := Create(lon)
	err := Redis.String_set(captchaKey(ident), str, 600*time.Second)
	return img, err
}

// AutoVerify 校验通过后立即作废验证码。旧实现只读不删，
// 同一个验证码在 600 秒 TTL 内可以被无限次重放。
func AutoVerify(ident string, cap_string string) bool {
	key := captchaKey(ident)
	ret, err := Redis.String_get(key)
	if err != nil {
		return false
	}
	if subtle.ConstantTimeCompare([]byte(ret), []byte(cap_string)) != 1 {
		failKey := key + ":fail"
		n, err := Redis.String_int64_incr(failKey, 1)
		if err == nil {
			_ = Redis.Expire(failKey, 10*time.Minute)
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
