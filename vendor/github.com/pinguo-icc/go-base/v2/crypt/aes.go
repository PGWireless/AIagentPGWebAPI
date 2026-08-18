package crypt

import (
	"crypto/aes"
	"crypto/cipher"
	"encoding/hex"
	"errors"
)

func EncryptAesCBC128Hex(data, key []byte, iv ...[]byte) (string, error) {
	dftIv := key
	if len(iv) > 0 {
		dftIv = iv[0]
	}

	retData, err := EncryptAesCBC128(data, key, dftIv)
	if err != nil {
		return "", err
	}

	return hex.EncodeToString(retData), nil
}

func EncryptAesCBC128(data, key, iv []byte) ([]byte, error) {
	data = PKCS7Encode(data, aes.BlockSize)

	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}

	ciphertext := make([]byte, len(data))

	if len(iv) != aes.BlockSize {
		return nil, errors.New("IV length must equal block size")
	}

	mode := cipher.NewCBCEncrypter(block, iv)
	mode.CryptBlocks(ciphertext, data)

	return ciphertext, nil
}

func DecryptAesCBC128Hex(data string, key string, iv ...string) (string, error) {
	dftIv := key
	if len(iv) > 0 {
		dftIv = iv[0]
	}

	dataByte, err := hex.DecodeString(data)
	if err != nil {
		return "", err
	}

	dataRet, err := DecryptAesCBC128(dataByte, []byte(key), []byte(dftIv))

	return string(dataRet), err
}

func DecryptAesCBC128(data, key, iv []byte) ([]byte, error) {
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}

	if len(data) < aes.BlockSize {
		return nil, errors.New("data too short")
	}

	if len(iv) != aes.BlockSize {
		return nil, errors.New("IV length must equal block size")
	}

	dataDst := make([]byte, len(data))
	mode := cipher.NewCBCDecrypter(block, iv)
	mode.CryptBlocks(dataDst, data)

	return PKCS7Decode(dataDst, aes.BlockSize), nil
}
