package crypto

import (
	"bytes"
	"crypto/aes"
	"crypto/cipher"
	"crypto/md5"
	"encoding/hex"
	"errors"
	"fmt"
	"minus_screen_report/pkg/lib/log"
	"strings"
)

const (
	serverAesKey = "rom_202308201900"
)

func AesEncrypt_hex(content string) string {
	key := []byte(serverAesKey)
	_str, err := AesEncrypt(key, key, []byte(content))
	if err != nil {
		log.Err("AesEncrypt_hex", content, err)
		return ""
	}
	return strings.ToUpper(hex.EncodeToString(_str))
}

func AesDecrypt_hex(content string) string {
	str, err := hex.DecodeString(content)
	if err != nil {
		log.Err("AesDecrypt_hex", content, err)
		return ""
	}
	key := []byte(serverAesKey)
	dstr, err := AesDecrypt(key, key, str)
	if err != nil {
		log.Err("AesDecrypt_hex", content, err)
		return ""
	}
	return string(dstr)
}

func AesEncrypt(key, iv, plaindata []byte) ([]byte, error) {
	if len(key) != 16 {
		return nil, errors.New("invalid decrypt key")
	}
	if len(iv) != 16 {
		return nil, errors.New("invalid decrypt iv")
	}
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, errors.New("invalid decrypt key")
	}
	data := PKCS5Padding(plaindata, aes.BlockSize)
	cipherdata := make([]byte, len(data))
	cipher.NewCBCEncrypter(block, iv).CryptBlocks(cipherdata, data)

	return cipherdata, nil
}

func AesDecrypt(key, iv, cipherdata []byte) ([]byte, error) {
	if len(key) != 16 {
		return nil, errors.New("invalid decrypt key")
	}
	if len(iv) != 16 {
		return nil, errors.New("invalid decrypt iv")
	}

	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, errors.New("invalid decrypt key")
	}
	if len(cipherdata)%block.BlockSize() != 0 {
		return nil, errors.New("crypto/cipher: input not full blocks")
	}
	plaindata := make([]byte, len(cipherdata))
	cipher.NewCBCDecrypter(block, iv).CryptBlocks(plaindata, cipherdata)

	return PKCS5UnPadding(plaindata, aes.BlockSize)
}

func PKCS5Padding(data []byte, blockSize int) []byte {
	padding := blockSize - len(data)%blockSize
	padtext := bytes.Repeat([]byte{byte(padding)}, padding)
	return append(data, padtext...)
}

func PKCS5UnPadding(data []byte, blockSize int) ([]byte, error) {
	length := len(data)
	if length == 0 || length%blockSize != 0 {
		return nil, errors.New("invalid data length")
	}
	unpadding := int(data[length-1])
	if unpadding == 0 || unpadding > blockSize {
		return nil, errors.New("invalid padding data")
	}
	padtext := data[length-unpadding:]
	for i := 0; i < unpadding; i++ {
		if padtext[i] != byte(unpadding) {
			return nil, errors.New("invalid padding data")
		}
	}
	return data[:(length - unpadding)], nil
}

//

func MD5(s string) string {
	return fmt.Sprintf("%x", md5.Sum([]byte(s)))
}

func MD5_16(s string) string {
	r := MD5(s)
	return r[8:24]
}
