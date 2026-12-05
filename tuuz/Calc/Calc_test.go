package Calc

import "testing"

func TestHex2DecInvalidInput(t *testing.T) {
	// 旧实现忽略 big.Int.SetString 的 ok 返回值，非法输入会 nil panic。
	for _, in := range []string{"zz", "0x", "xyz", "0xGG"} {
		if got := Hex2Dec(in); got != 0 {
			t.Fatalf("Hex2Dec(%q) = %d, want 0", in, got)
		}
	}
}

func TestHex2DecValidInput(t *testing.T) {
	if got := Hex2Dec("0x1A"); got != 26 {
		t.Fatalf("Hex2Dec(0x1A) = %d, want 26", got)
	}
	if got := Hex2Dec("FF"); got != 255 {
		t.Fatalf("Hex2Dec(FF) = %d, want 255", got)
	}
}
