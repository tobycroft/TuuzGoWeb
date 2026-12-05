package BaseController

import (
	"net/http"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
	"main.go/config/app_conf"
	"main.go/tuuz/RET"
	"main.go/tuuz/Redis"
)

type rateBucket struct {
	count   int
	resetAt time.Time
}

var (
	rateMu        sync.Mutex
	rateBuckets   = make(map[string]*rateBucket)
	lastRateSweep time.Time
)

// RateLimitController 按客户端 IP 做每分钟限流。
// Redis 可用时走共享计数器；未启用 Redis 时退化为进程内计数器。
func RateLimitController() gin.HandlerFunc {
	return func(c *gin.Context) {
		limit := app_conf.RateLimitPerMinute
		if limit <= 0 {
			c.Next()
			return
		}

		key := "rate:" + c.ClientIP()
		allowed := false
		if result, err := Redis.RedisRateLimit_minute(key, limit); err == nil && result != nil {
			allowed = result.Allowed > 0
		} else {
			allowed = localAllow(key, limit)
		}
		if !allowed {
			c.JSON(RET.Ret_fail(http.StatusTooManyRequests, nil, "请求过于频繁"))
			c.Abort()
			return
		}
		c.Next()
	}
}

// localAllow 是固定窗口计数器。窗口过期后重置，条目过多时顺带清理过期项。
func localAllow(key string, limit int) bool {
	now := time.Now()

	rateMu.Lock()
	defer rateMu.Unlock()

	// 原实现每次超过 10000 条都全量遍历，高基数 IP 攻击下会变成 O(n) 的 CPU 热点。
	// 加时间节流，最多每分钟扫一次。
	if len(rateBuckets) > 10000 && now.Sub(lastRateSweep) > time.Minute {
		lastRateSweep = now
		for k, b := range rateBuckets {
			if now.After(b.resetAt) {
				delete(rateBuckets, k)
			}
		}
	}

	b, ok := rateBuckets[key]
	if !ok || now.After(b.resetAt) {
		b = &rateBucket{resetAt: now.Add(time.Minute)}
		rateBuckets[key] = b
	}
	if b.count >= limit {
		return false
	}
	b.count++
	return true
}
