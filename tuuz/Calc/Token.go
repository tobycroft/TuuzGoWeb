package Calc

import (
	"crypto/rand"
	"encoding/hex"
	"strconv"
	"sync"
	"time"
)

// GenerateToken 返回 256 位密码学随机 token。
// 旧实现是 Md5(UnixNano + Rand(0,99999999))，熵只有时间戳加约 27 位随机数且无盐，可被预测。
func GenerateToken() (string, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}

var (
	orderMu  sync.Mutex
	orderSec int64
	orderNum int64
)

// GenerateOrderId 生成订单号。旧实现用每秒清零的原子计数器，
// 而 ticker 的重置时刻和墙上时钟的秒边界不对齐，同一秒内可能产生重复订单号。
func GenerateOrderId() string {
	now := time.Now()
	sec := now.Unix()

	orderMu.Lock()
	if sec != orderSec {
		orderSec = sec
		orderNum = 0
	}
	orderNum++
	num := orderNum
	orderMu.Unlock()

	return now.Format("D20060102T150405U") + strconv.FormatInt(sec, 10) + "R" + strconv.FormatInt(num, 10)
}
