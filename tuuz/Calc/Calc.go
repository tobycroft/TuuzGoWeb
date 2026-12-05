package Calc

import (
	"crypto/rand"
	"math"
	"math/big"
	"strconv"
	"strings"
	"time"
)

func Mt_rand(min, max int64) int64 {
	return Rand[int64](min, max)
}

func Seed() int64 {
	num, _ := rand.Int(rand.Reader, big.NewInt(999999999))
	return num.Int64() + time.Now().UnixNano()
}

// Rand 返回 [min, max) 内的随机数，用 crypto/rand 而不是 math/rand。
// 旧实现每次调用都对全局 math/rand 重新 Seed（Go 1.20 起已废弃），
// 拿它生成 token、验证码这类安全相关值是不合格的。
func Rand[T int | int64](min, max T) T {
	if min == max {
		return min
	}
	lo, hi := int64(min), int64(max)
	if lo > hi {
		lo, hi = hi, lo
	}
	span := hi - lo
	if span <= 0 {
		return min
	}
	n, err := rand.Int(rand.Reader, big.NewInt(span))
	if err != nil {
		// fail closed：系统熵源故障时宁可让本次请求失败，也不能退化成可预测的随机数。
		panic(err)
	}
	return T(lo + n.Int64())
}

func Any2Int64(any interface{}) int64 {
	ret, err := Any2Int64_2(any)
	if err != nil {
		return -99999998
	}
	return ret
}

func Any2Int64_2(any interface{}) (int64, error) {
	return String2Int64(Any2String(any))
}

func Any2Float64(any interface{}) float64 {
	ret, err := String2Float64(Any2String(any))
	if err != nil {
		return 0
	}
	return ret
}
func Any2Float64_2(any interface{}) (float64, error) {
	return String2Float64(Any2String(any))
}

func Any2Int(any interface{}) int {
	ret, err := Any2Int_2(any)
	if err != nil {
		return -99999998
	}
	return ret
}

func Any2Int_2(any interface{}) (int, error) {
	return String2Int(Any2String(any))
}

func Hex2Dec(val string) int64 {
	val = strings.TrimPrefix(strings.TrimPrefix(val, "0x"), "0X")
	if val == "" {
		return 0
	}
	n, ok := new(big.Int).SetString(val, 16)
	if !ok {
		// 旧实现忽略 ok 返回，非法输入会让 n 为 nil，随后 n.Int64() panic。
		return 0
	}
	return n.Int64()
}

func Dec2Hex(val int64) string {
	n := strconv.FormatInt(val, 16)
	return n
}

func Hexdec(str string) (int64, error) {
	return strconv.ParseInt(str, 16, 0)
}

func Transfer2Eth(value float64, decimal int) float64 {
	return value / math.Pow10(Any2Int(decimal))
}

func Round(x float64, decimal int) float64 {
	n := math.Pow10(decimal)
	return math.Trunc((x+0.5/n)*n) / n
}

func Decimal(x float64, decimal int) string {
	value := strconv.FormatFloat(x, 'f', decimal, 64)
	return value
}
