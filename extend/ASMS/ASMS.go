package ASMS

import (
	"errors"
	"os"
	"strings"
	"time"

	"github.com/Unknwon/goconfig"
	"github.com/tobycroft/AossGoSdk"
	"main.go/tuuz/Calc"
	"main.go/tuuz/ConfEnv"
	"main.go/tuuz/Redis"
)

/*
 *
 * 请将本文件与文件夹放入TuuzGo的extend文件夹下
 *
 * 上面的token为API系统的标识符，用于区分项目
 *
 */

func init() {
	_ready()
}

var name string
var token string

func _ready() {
	for attempt := 0; attempt < 3; attempt++ {
		cfg, err := goconfig.LoadConfigFile("conf.ini")
		if err != nil {
			// &goconfig.ConfigFile{} 的内部 map 为 nil，SetValue 会 panic。
			cfg, _ = goconfig.LoadFromReader(strings.NewReader(""))
		}

		value, err := cfg.GetSection("asms")
		if err != nil {
			cfg.SetValue("asms", "name", "")
			cfg.SetValue("asms", "token", "")
			if err := goconfig.SaveConfigFile(cfg, "conf.ini"); err != nil {
				return
			}
			_ = os.Chmod("conf.ini", 0600)
			continue
		}
		name = ConfEnv.Or(value["name"], "ASMS_NAME")
		token = ConfEnv.Or(value["token"], "ASMS_TOKEN")
		return
	}
}

func Sms_send(phone, quhao, text, ip any) error {
	var sms AossGoSdk.ASMS
	sms.Name = name
	sms.Token = token
	return sms.Sms_send(phone, quhao, text, ip)
}

const (
	// MaxVerifyAttempts 单个手机号在验证码有效期内的最大验证尝试次数。
	MaxVerifyAttempts = 5
	// MaxSendsPerIPMinute / MaxSendsPerIPDay 限制单个来源 IP 的发送量，防止短信轰炸。
	MaxSendsPerIPMinute = 5
	MaxSendsPerIPDay    = 50
)

func keyFor(subject any, suffix string) string {
	return "__asms__" + suffix + Calc.Md5(Calc.Any2String(subject))
}

// counter 返回 key 的当前计数值；Redis 未启用时返回 0。
func counter(key string) int64 {
	n, err := Redis.String_getInt64(key)
	if err != nil {
		return 0
	}
	return n
}

func incr(key string, ttl time.Duration) int64 {
	n, err := Redis.String_int64_incr(key, 1)
	if err == nil && n == 1 {
		_ = Redis.Expire(key, ttl)
	}
	return n
}

func clearKey(key string) {
	_ = Redis.Del(key)
}

// sendAllowed 在原有的"同手机号 1 分钟 1 条"之外，增加来源 IP 的分钟/日配额。
// Redis 不可用时退化为只检查手机号（原行为）。
func sendAllowed(phone, ip any) bool {
	_ = phone
	if counter(keyFor(ip, "min:")) >= MaxSendsPerIPMinute {
		return false
	}
	if counter(keyFor(ip, "day:")) >= MaxSendsPerIPDay {
		return false
	}
	incr(keyFor(ip, "min:"), time.Minute)
	incr(keyFor(ip, "day:"), 24*time.Hour)
	return true
}

func Sms_single(phone any, quhao, text, ip any, code int64) error {
	if len(Api_find_in1(phone)) > 0 {
		return errors.New("你已经发送验证码，请稍后再次发送")
	}
	if !sendAllowed(phone, ip) {
		return errors.New("发送过于频繁，请稍后重试")
	}
	if err := Sms_send(phone, quhao, text, ip); err != nil {
		return err
	}
	if !Api_insert(phone, code) {
		return errors.New("验证码数据库插入失败")
	}
	clearKey(keyFor(phone, "fail:"))
	return nil
}

// verify 统一校验：成功后立即销毁验证码和失败计数，失败则累加计数。
// 原实现只查不删，同一个验证码在 10 分钟窗口内可以无限重放。
func verify(phone, code any, minutes int) error {
	failKey := keyFor(phone, "fail:")
	if counter(failKey) >= MaxVerifyAttempts {
		Api_delete(phone)
		clearKey(failKey)
		return errors.New("尝试次数过多，验证码已作废")
	}

	found := false
	if minutes == 5 {
		found = len(Api_find_in5(phone, code)) > 0
	} else {
		found = len(Api_find_in10(phone, code)) > 0
	}
	if !found {
		incr(failKey, 10*time.Minute)
		return errors.New("验证码出错")
	}

	Api_delete(phone)
	clearKey(failKey)
	return nil
}

func Sms_verify_in10(phone, code any) error {
	return verify(phone, code, 10)
}

func Sms_verify_in5(phone, code any) error {
	// 原实现误调 Api_find_in10，5 分钟窗口实际是 10 分钟。
	return verify(phone, code, 5)
}
