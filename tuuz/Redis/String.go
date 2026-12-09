package Redis

import (
	"context"
	"time"

	"main.go/config/app_conf"
)

func String_set(key string, value interface{}, exp time.Duration) error {
	if !ready() {
		return ErrNotConnected
	}
	return goredis.Set(context.Background(), app_conf.Project+":"+key, value, exp).Err()
}

func String_get(key string) (string, error) {
	if !ready() {
		return "", ErrNotConnected
	}
	return goredis.Get(context.Background(), app_conf.Project+":"+key).Result()
}

func String_getset(key string, value interface{}) (string, error) {
	if !ready() {
		return "", ErrNotConnected
	}
	return goredis.GetSet(context.Background(), app_conf.Project+":"+key, value).Result()
}

func String_getInt(key string) (int, error) {
	if !ready() {
		return 0, ErrNotConnected
	}
	return goredis.Get(context.Background(), app_conf.Project+":"+key).Int()
}

func String_getInt64(key string) (int64, error) {
	if !ready() {
		return 0, ErrNotConnected
	}
	return goredis.Get(context.Background(), app_conf.Project+":"+key).Int64()
}

func String_getFloat64(key string) (float64, error) {
	if !ready() {
		return 0, ErrNotConnected
	}
	return goredis.Get(context.Background(), app_conf.Project+":"+key).Float64()
}

func String_getBytes(key string) ([]byte, error) {
	if !ready() {
		return nil, ErrNotConnected
	}
	return goredis.Get(context.Background(), app_conf.Project+":"+key).Bytes()
}

func String_getBool(key string) (bool, error) {
	if !ready() {
		return false, ErrNotConnected
	}
	return goredis.Get(context.Background(), app_conf.Project+":"+key).Bool()
}

func String_getTime(key string) (time.Time, error) {
	if !ready() {
		return time.Time{}, ErrNotConnected
	}
	return goredis.Get(context.Background(), app_conf.Project+":"+key).Time()
}

func String_length(key string) (int64, error) {
	if !ready() {
		return 0, ErrNotConnected
	}
	return goredis.StrLen(context.Background(), app_conf.Project+":"+key).Result()
}

func String_float64_incr(key string, incr float64) (float64, error) {
	if !ready() {
		return 0, ErrNotConnected
	}
	return goredis.IncrByFloat(context.Background(), app_conf.Project+":"+key, incr).Result()
}

func String_int64_incr(key string, incr int64) (int64, error) {
	if !ready() {
		return 0, ErrNotConnected
	}
	return goredis.IncrBy(context.Background(), app_conf.Project+":"+key, incr).Result()
}

func String_int64_decr(key string, decr int64) (int64, error) {
	if !ready() {
		return 0, ErrNotConnected
	}
	return goredis.DecrBy(context.Background(), app_conf.Project+":"+key, decr).Result()
}
