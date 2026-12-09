package AES1

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"errors"
	"io"
)

// AESEncrypt 用 AES-GCM 加密，输出格式为 nonce || ciphertext || tag。
// 旧实现是 CBC + 固定 IV（IV 直接取密钥前 16 字节）且没有认证标签，
// 相同明文永远产生相同密文，还会把密钥材料暴露在 IV 位置。
func AESEncrypt(origData, key []byte) ([]byte, error) {
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}
	nonce := make([]byte, gcm.NonceSize())
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return nil, err
	}
	return gcm.Seal(nonce, nonce, origData, nil), nil
}

// AESDecrypt 解密 AESEncrypt 的输出。密文被篡改时 GCM 校验会失败并返回错误。
func AESDecrypt(crypted, key []byte) ([]byte, error) {
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}
	if len(crypted) < gcm.NonceSize() {
		return nil, errors.New("密文长度不足")
	}
	nonce, body := crypted[:gcm.NonceSize()], crypted[gcm.NonceSize():]
	return gcm.Open(nil, nonce, body, nil)
}
