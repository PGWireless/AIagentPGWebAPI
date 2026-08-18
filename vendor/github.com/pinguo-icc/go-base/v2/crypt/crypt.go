package crypt

import (
	"bytes"
	"crypto/cipher"
	"crypto/des"
	"encoding/base64"

	"github.com/pinguo-icc/go-base/v2/sign"
)

// DefaultKey 默认混淆 key
const DefaultKey = "17obdrlg3"

// PinguoEncrypt 品果加密
// text 需要加密的字符串
// 加密key 默认为17obdrlg3
func PinguoEncrypt(text string, dk ...string) string {
	salt := DefaultKey
	if len(dk) == 1 {
		salt = dk[0]
	}

	return Base64URLSafeEncode(EncryptDESBase64(text, salt))
}

// PinguoDecrypt 品果解密
// text 需要解密的字符串
// 解密key 默认为17obdrlg3
func PinguoDecrypt(text string, dk ...string) string {
	salt := DefaultKey
	if len(dk) == 1 {
		salt = dk[0]
	}

	return DecodeDESBase64(Base64URLSafeDecode(text), salt)
}

// EncryptDESBase64("abcd", sign.DefaultKey)=="QlM1CD1hFi8="
func EncryptDESBase64(text string, dk ...string) string {
	key := sign.DefaultKey
	if len(dk) == 1 {
		key = dk[0]
	}

	key = sign.PinguoMD5(key)
	sKey := key[0:8]
	des := Encrypt3Des(text, sKey)

	return des
}

// DecodeDESBase64("QlM1CD1hFi8=", sign.DefaultKey)=="abcd"
func DecodeDESBase64(text string, dk ...string) string {
	key := sign.DefaultKey
	if len(dk) == 1 {
		key = dk[0]
	}

	key = sign.PinguoMD5(key)
	sKey := key[0:8]
	des := Decrypt3Des(text, sKey)

	return des
}

func Base64URLSafeEncode(str string) string {
	return base64.URLEncoding.EncodeToString([]byte(str))

}

func Base64URLSafeDecode(str string) string {
	sByte, _ := base64.URLEncoding.DecodeString(str)
	nStr := string(sByte)

	return nStr
}

// 3des encrypt
func Encrypt3Des(data, key string) string {
	dataBytes := PKCS7Encode([]byte(data), des.BlockSize)
	keyBytes, encBytes := make([]byte, 24), make([]byte, len(dataBytes))

	// copy up to 24 bytes from key
	copy(keyBytes, key)
	block, _ := des.NewTripleDESCipher(keyBytes)
	blockMode := cipher.NewCBCEncrypter(block, keyBytes[:8])
	blockMode.CryptBlocks(encBytes, dataBytes)

	return base64.StdEncoding.EncodeToString(encBytes)
}

// 3des decrypt
func Decrypt3Des(data, key string) string {
	dataBytes, err := base64.StdEncoding.DecodeString(data)
	keyBytes, decBytes := make([]byte, 24), make([]byte, len(dataBytes))

	// check base64 data
	if err != nil || len(dataBytes) == 0 {
		return ""
	}

	// copy up to 24 bytes from key
	copy(keyBytes, key)
	block, _ := des.NewTripleDESCipher(keyBytes)
	blockMode := cipher.NewCBCDecrypter(block, keyBytes[:8])
	blockMode.CryptBlocks(decBytes, dataBytes)

	return string(PKCS7Decode(decBytes, des.BlockSize))
}

// PKCS7 encode
func PKCS7Encode(data []byte, size int) []byte {
	numBytes := size - len(data)%size
	padBytes := bytes.Repeat([]byte{byte(numBytes)}, numBytes)
	return append(data, padBytes...)
}

// PKCS7 decode
func PKCS7Decode(data []byte, size int) []byte {
	length := len(data)
	numBytes := int(data[length-1])
	if 1 <= numBytes && numBytes <= size {
		return data[:length-numBytes]
	}
	return data
}
