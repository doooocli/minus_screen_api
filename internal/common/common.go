package common

import (
	"bytes"
	"crypto/md5"
	"errors"
	"fmt"
	"io"
	"math/rand"
	"mime/multipart"
	libcom "minus_screen_api/internal/server/com"
	"os"
	"regexp"
	"strings"
)

// 判断元素是否在数组中
func Contains[T comparable](slice []T, element T) bool {
	for _, item := range slice {
		if item == element {
			return true
		}
	}
	return false
}

// 去除html标签
func StripHTMLTags(html string) string {
	re := regexp.MustCompile(`<[^>]*>`)
	return re.ReplaceAllString(html, "")
}

type CheckArgMap struct {
	Key string
	Msg string
}

// 参数校验
func CheckArgRequired(args libcom.ReqArgs, required ...CheckArgMap) error {
	for _, v := range required {
		param := args.Get(v.Key)
		if strings.Trim(param, " ") == "" {
			return errors.New(v.Msg)
		}
	}
	return nil
}

// 路径判断
func PathExists(path string) (bool, error) {
	_, err := os.Stat(path)
	if err == nil {
		return true, nil
	}
	if os.IsNotExist(err) {
		return false, nil
	}
	return false, err
}

// GetFileMD5 获取文件md5
func GetFileMD5(f multipart.File) (string, error) {
	var md5str string
	md5hash := md5.New()
	if _, err := io.Copy(md5hash, f); err != nil {
		return "", err
	}
	has := md5hash.Sum(nil)
	md5str = fmt.Sprintf("%x", has)
	return md5str, nil
}

func GetWhereStr(filedKeys []string) string {
	var buffer bytes.Buffer
	if len(filedKeys) > 0 {
		for index, filed := range filedKeys {
			if index == 0 {
				buffer.WriteString(" Where ")
			} else {
				buffer.WriteString(" And ")
			}

			buffer.WriteString(filed)
			buffer.WriteString(" = ?")
		}
	}
	where := buffer.String()
	return where
}

func GetRandNum(Scope int) int {
	return rand.Intn(Scope)
}
