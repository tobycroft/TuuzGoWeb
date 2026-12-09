package Redis

import (
	"context"
	"errors"
	"time"

	"main.go/config/app_conf"
)

// ErrNotConnected 在 Redis 未启用时返回，避免对 nil 客户端调用方法导致 panic。
var ErrNotConnected = errors.New("redis 未启用或未连接")

func Del(key string) error {
	if !ready() {
		return ErrNotConnected
	}
	return goredis.Del(context.Background(), app_conf.Project+":"+key).Err()
}

func Expire(key string, duration time.Duration) error {
	if !ready() {
		return ErrNotConnected
	}
	return goredis.Expire(context.Background(), app_conf.Project+":"+key, duration).Err()
}

func ExpireTime(key string) (time.Duration, error) {
	if !ready() {
		return 0, ErrNotConnected
	}
	return goredis.TTL(context.Background(), app_conf.Project+":"+key).Result()
}

func ExpireAt(key string, expire_at time.Time) error {
	if !ready() {
		return ErrNotConnected
	}
	return goredis.ExpireAt(context.Background(), app_conf.Project+":"+key, expire_at).Err()
}

func CheckExists(key string) bool {
	if !ready() {
		return false
	}
	row, err := goredis.Exists(context.Background(), app_conf.Project+":"+key).Result()
	if err != nil {
		return false
	}
	return row > 0
}
