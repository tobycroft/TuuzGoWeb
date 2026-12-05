package RSA

import (
	"crypto"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/x509"
	"encoding/base64"
	"encoding/hex"
	"encoding/pem"
	"errors"
	"strings"
)

const (
	PEM_BEGIN = "-----BEGIN RSA PRIVATE KEY-----\n"
	PEM_END   = "\n-----END RSA PRIVATE KEY-----"
)

// RsaSign 用私钥签名，返回 base64 编码的签名。
// 旧实现把错误吞掉或直接 panic，现在统一返回 error。
func RsaSign(signContent string, key string, hash crypto.Hash) (string, error) {
	privateKey, err := ParsePrivateKey(key)
	if err != nil {
		return "", err
	}

	hashes := sha256.Sum256([]byte(signContent))
	//有些公司这里使用二重签，这里记得先hash
	hashHex := hex.EncodeToString(hashes[:])
	hashes = sha256.Sum256([]byte(hashHex))

	signature, err := rsa.SignPKCS1v15(rand.Reader, privateKey, hash, hashes[:])
	if err != nil {
		return "", err
	}
	return base64.StdEncoding.EncodeToString(signature), nil
}

// ParsePrivateKey 同时支持 PKCS1 和 PKCS8 两种私钥编码。
func ParsePrivateKey(privateKey string) (*rsa.PrivateKey, error) {
	block, _ := pem.Decode([]byte(FormatPrivateKey(privateKey)))
	if block == nil {
		return nil, errors.New("私钥信息错误")
	}

	if priv, err := x509.ParsePKCS1PrivateKey(block.Bytes); err == nil {
		return priv, nil
	}

	key, err := x509.ParsePKCS8PrivateKey(block.Bytes)
	if err != nil {
		return nil, err
	}
	priv, ok := key.(*rsa.PrivateKey)
	if !ok {
		return nil, errors.New("不是 RSA 私钥")
	}
	return priv, nil
}

// FormatPrivateKey 只在调用方给的是裸 base64 时才补 PKCS1 头尾，
// 已经带 PEM 头的（包括 PKCS8）原样返回。
func FormatPrivateKey(privateKey string) string {
	if strings.Contains(privateKey, "-----BEGIN") {
		return privateKey
	}
	return PEM_BEGIN + privateKey + PEM_END
}
