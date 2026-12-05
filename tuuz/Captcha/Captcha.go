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
		return false
	}
	if err := Redis.Del(key); err != nil {
		log.Print(err)
	}
	return true
}

func captchaKey(ident string) string {
	return "__captcha__" + Calc.Md5(ident)
}
