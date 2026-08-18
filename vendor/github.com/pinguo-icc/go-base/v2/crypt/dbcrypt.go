package crypt

import (
	"crypto/aes"
	"crypto/cipher"
	"encoding/base64"
)

// defaultIV 默认 IV
var defaultIV = []byte{230, 55, 121, 247, 160, 180, 223, 8, 244, 4, 11, 243, 137, 225, 172, 170}

// DBEncryptStringDefault 将数据按 AES-128-CBC 方式编码
// iv 采用默认值
// 编码结果将按照标准 base64 方式编码后返回
func DBEncryptStringDefault(data, key string) (string, error) {
	dst, err := DBEncrypt([]byte(data), []byte(key), defaultIV)
	if err != nil {
		return "", err
	}
	return string(dst), nil
}

// DBEncryptDefault 将数据按 AES-128-CBC 方式编码
// iv 采用默认值
// 编码结果将按照标准 base64 方式编码后返回
func DBEncryptDefault(data, key []byte) ([]byte, error) {
	return DBEncrypt(data, key, defaultIV)
}

// DBEncrypt 将数据按 AES-128-CBC 方式编码
// 编码结果将按照标准 base64 方式编码后返回
func DBEncrypt(data, key, iv []byte) ([]byte, error) {
	k, err := normalizeKey(key)
	if err != nil {
		return nil, err
	}
	block, err := aes.NewCipher(k)
	if err != nil {
		return nil, err
	}
	data = PKCS7Encode(data, block.BlockSize())

	dst := make([]byte, len(data))
	mode := cipher.NewCBCEncrypter(block, iv)
	mode.CryptBlocks(dst, data)

	return Base64StdEncode(dst), nil
}

func normalizeKey(key []byte) ([]byte, error) {
	n := len(key)
	switch n {
	case 16, 24, 32:
		return key, nil
	}

	switch {
	case n < 16:
		n = 16
	case n < 24:
		n = 24
	case n < 32:
		n = 32
	default:
		return nil, aes.KeySizeError(n)
	}

	k := make([]byte, n)
	for i := 0; i < len(key); i++ {
		k[i] = key[i]
	}
	return k, nil
}

// Base64StdDecode 标准 base64 解码
func Base64StdEncode(src []byte) []byte {
	dst := make([]byte, base64.StdEncoding.EncodedLen(len(src)))
	base64.StdEncoding.Encode(dst, src)
	return dst
}

// DBDecryptDefault 将数据按 AES-128-CBC 方式解码
// iv 采用默认值
// 解码结果将按照标准 base64 方式解码后返回
func DBDecryptDefault(data, key []byte) ([]byte, error) {
	return DBDecrypt(data, key, defaultIV)
}

// DBDecrypt 将数据按 AES-128-CBC 方式解码
// 解码结果将按照标准 base64 方式解码后返回
func DBDecrypt(data, key, iv []byte) ([]byte, error) {
	k, err := normalizeKey(key)
	if err != nil {
		return nil, err
	}
	block, err := aes.NewCipher(k)
	if err != nil {
		return nil, err
	}
	data, err = Base64StdDecode(data)
	if err != nil {
		return nil, err
	}

	dst := make([]byte, len(data))
	mode := cipher.NewCBCDecrypter(block, iv)
	mode.CryptBlocks(dst, data)

	return PKCS7Decode(dst, block.BlockSize()), nil
}

// Base64StdDecode 标准 base64 解码
func Base64StdDecode(src []byte) ([]byte, error) {
	dst := make([]byte, base64.StdEncoding.DecodedLen(len(src)))
	n, err := base64.StdEncoding.Decode(dst, src)
	if err != nil {
		return nil, err
	}
	return dst[:n], nil
}
