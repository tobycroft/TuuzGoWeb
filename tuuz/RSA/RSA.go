package RSA

import (
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/x509"
	"encoding/pem"
	"errors"
	"main.go/tuuz/Base64"
)

func EncB64(publicKey string, origData []byte) (string, error) {
	ret, err := Encrypt(publicKey, origData)
	if err != nil {
		return "", err
	}
	return Base64.Encode(ret), nil
}

// Encrypt 用 OAEP 加密。旧实现用 PKCS1v15，且对公钥做了无检查的类型断言，类型不符时直接 panic。
func Encrypt(publicKey string, origData []byte) ([]byte, error) {
	pub, err := ParsePublicKey(publicKey)
	if err != nil {
		return nil, err
	}
	return rsa.EncryptOAEP(sha256.New(), rand.Reader, pub, origData, nil)
}

func Decrypt(privateKey string, ciphertext []byte) ([]byte, error) {
	priv, err := ParsePrivateKey(privateKey)
	if err != nil {
		return nil, err
	}
	return rsa.DecryptOAEP(sha256.New(), rand.Reader, priv, ciphertext, nil)
}

func DecB64(privateKey string, base64string string) ([]byte, error) {
	b64, err := Base64.Decode(base64string)
	if err != nil {
		return nil, err
	}
	return Decrypt(privateKey, b64)
}

func ParsePublicKey(publicKey string) (*rsa.PublicKey, error) {
	block, _ := pem.Decode([]byte(publicKey))
	if block == nil {
		return nil, errors.New("公钥格式错误")
	}
	pubInterface, err := x509.ParsePKIXPublicKey(block.Bytes)
	if err != nil {
		return nil, err
	}
	pub, ok := pubInterface.(*rsa.PublicKey)
	if !ok {
		return nil, errors.New("不是 RSA 公钥")
	}
	return pub, nil
}
