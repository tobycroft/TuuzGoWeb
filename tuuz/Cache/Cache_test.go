package Cache

import (
	"fmt"
	"sync"
	"testing"
	"time"
)

func TestConcurrentAccess(t *testing.T) {
	var wg sync.WaitGroup
	for i := 0; i < 64; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			key := fmt.Sprintf("key-%d", i%8)
			Cache(key, i, 30)
			Get(key)
		}(i)
	}
	wg.Wait()
}

func TestExpiry(t *testing.T) {
	Cache("expiring", "value", 0.2)
	if _, ok := Get("expiring"); !ok {
		t.Fatal("刚写入的缓存不应立即过期")
	}
	time.Sleep(300 * time.Millisecond)
	if _, ok := Get("expiring"); ok {
		t.Fatal("过期缓存仍然可读")
	}
}
