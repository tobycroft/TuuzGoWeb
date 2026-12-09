package Calc

import (
	"encoding/hex"
	"testing"
)

func TestGenerateTokenIsRandom(t *testing.T) {
	seen := make(map[string]bool)
	for i := 0; i < 100; i++ {
		token, err := GenerateToken()
		if err != nil {
			t.Fatalf("GenerateToken: %v", err)
		}
		raw, err := hex.DecodeString(token)
		if err != nil || len(raw) != 32 {
			t.Fatalf("token 不是 256 位随机数: %q", token)
		}
		if seen[token] {
			t.Fatalf("生成了重复 token: %q", token)
		}
		seen[token] = true
	}
}
