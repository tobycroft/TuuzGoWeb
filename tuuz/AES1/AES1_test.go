package AES1

import (
	"bytes"
	"testing"
)

func TestEncryptDecryptRoundTrip(t *testing.T) {
	key := []byte("0123456789abcdef0123456789abcdef")
	plain := []byte("tuuzgoweb 安全测试")

	cipher1, err := AESEncrypt(plain, key)
	if err != nil {
		t.Fatalf("encrypt: %v", err)
	}
	cipher2, err := AESEncrypt(plain, key)
	if err != nil {
		t.Fatalf("encrypt again: %v", err)
	}
	if bytes.Equal(cipher1, cipher2) {
		t.Fatal("相同明文产生了相同密文，IV 没有随机化")
	}

	got, err := AESDecrypt(cipher1, key)
	if err != nil {
		t.Fatalf("decrypt: %v", err)
	}
	if !bytes.Equal(got, plain) {
		t.Fatalf("明文不一致: %q", got)
	}

	cipher1[0] ^= 1
	if _, err := AESDecrypt(cipher1, key); err == nil {
		t.Fatal("密文被篡改后 GCM 校验竟然通过")
	}
}

func TestInvalidInputs(t *testing.T) {
	if _, err := AESEncrypt([]byte("x"), []byte("short")); err == nil {
		t.Fatal("非法密钥长度应当返回错误")
	}
	if _, err := AESDecrypt([]byte("x"), []byte("0123456789abcdef0123456789abcdef")); err == nil {
		t.Fatal("过短密文应当返回错误")
	}
}
