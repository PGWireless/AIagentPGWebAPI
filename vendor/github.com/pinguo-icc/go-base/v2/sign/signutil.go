package sign

import (
	"crypto/md5"
	"encoding/hex"
	"io"
)

// DefaultKey 默认加密 key
const DefaultKey = "PINGUOSOFT"

// pinguoMD5("111111", DefaultKey)==c6aedc5fc311e463d4f119941474545d
func PinguoMD5(data string, dk ...string) string {
	key := DefaultKey
	if len(dk) == 1 {
		key = dk[0]
	}
	mh := md5.New()
	io.WriteString(mh, data)
	mb := mh.Sum(nil)

	kl := len(key)
	out := [md5.Size]byte{}

	for i := 0; i < md5.Size; i++ {
		if kl > 0 {
			out[i] = mb[i] ^ byte(key[i%kl])
		} else {
			if i%2 == 0 {
				out[i] = mb[i/2] >> 4
			} else {
				out[i] = mb[i/2] & 0xF
			}

			// compatible with bad version of php
			if out[i] >= 0xA {
				out[i] = 0
			}
		}
	}

	return hex.EncodeToString(out[:])
}
