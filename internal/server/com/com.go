package com

import (
	"crypto/md5"
	"fmt"
	"strings"
)

func GetMD5(s string) string {
	return fmt.Sprintf("%x", md5.Sum([]byte(s)))
}

func GetMD5Upper(s string) string {
	return strings.ToUpper(GetMD5(s))
}
