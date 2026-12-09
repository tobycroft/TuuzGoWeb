package ASMS

import (
	"errors"
	"os"

	"github.com/tobycroft/AossGoSdk"
	_ "main.go/tuuz/ConfEnv"
)

/*
 *
 * 请将本文件与文件夹放入TuuzGo的extend文件夹下
 *
 * 上面的token为API系统的标识符，用于区分项目
 *

 *
 */

func init() {
	_ready()
}

var name string
var token string

func _ready() {
	name = os.Getenv("ASMS_NAME")
	token = os.Getenv("ASMS_TOKEN")
}

func Sms_send(phone, quhao, text, ip any) error {
	var sms AossGoSdk.ASMS
	sms.Name = name
	sms.Token = token
	return sms.Sms_send(phone, quhao, text, ip)
}

func Sms_single(phone any, quhao, text, ip any, code int64) error {
	recent, err := Api_recent_send(phone)
	if err != nil {
		return errors.New("短信发送状态查询失败")
	}
	if recent {
		return errors.New("你已经发送验证码，请稍后再次发送")
	}
	err = Sms_send(phone, quhao, text, ip)
	if err != nil {
		return err
	} else {
		if !Api_insert(phone, code) {
			return errors.New("验证码数据库插入失败")
		}
		return nil
	}
}

func Sms_verify_in10(phone, code any) error {
	if Api_consume_in10(phone, code) {
		return nil
	}
	return errors.New("验证码出错")
}

func Sms_verify_in5(phone, code any) error {
	if Api_consume_in5(phone, code) {
		return nil
	}
	return errors.New("验证码出错")
}
