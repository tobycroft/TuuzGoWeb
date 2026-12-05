package Cache

import (
	"sync"
	"time"
)

type entry struct {
	value    interface{}
	expireAt int64
}

// 旧实现把数据放在导出的裸 map 里且完全没有加锁，并发读写会触发
// fatal error: concurrent map writes，这个错误 gin.Recovery 拦不住，进程直接退出。
var (
	mu      sync.Mutex
	entries = make(map[string]entry)
	timer   sync.Once
)

// Cache 写入一条缓存，duration 单位是秒。
func Cache(key string, value interface{}, duration float64) {
	if config() != 1 {
		return
	}
	timer.Do(func() { go Timer() })

	mu.Lock()
	entries[key] = entry{value: value, expireAt: time.Now().Add(time.Duration(duration * float64(time.Second))).UnixNano()}
	mu.Unlock()
}

// Get 读取缓存，不存在或已过期时返回 false。
func Get(key string) (interface{}, bool) {
	mu.Lock()
	defer mu.Unlock()

	e, ok := entries[key]
	if !ok {
		return nil, false
	}
	if e.expireAt <= time.Now().UnixNano() {
		delete(entries, key)
		return nil, false
	}
	return e.value, true
}

func Delete(key string) {
	mu.Lock()
	delete(entries, key)
	mu.Unlock()
}

func Len() int {
	mu.Lock()
	defer mu.Unlock()
	return len(entries)
}

// Timer 定期清理过期条目。旧实现的过期时间被写进了错误的桶，
// 条目会在下一个 tick 就被删掉，等于缓存完全没生效。
func Timer() {
	ticker := time.NewTicker(time.Second)
	defer ticker.Stop()

	for now := range ticker.C {
		ts := now.UnixNano()
		mu.Lock()
		for k, e := range entries {
			if e.expireAt <= ts {
				delete(entries, k)
			}
		}
		mu.Unlock()
	}
}
