package com

import (
	"bytes"
	"encoding/base64"
	"minus_screen_report/pkg/lib/json"
	"minus_screen_report/pkg/lib/log"
	"strings"
)

func JsonEncode(v interface{}) (string, error) {
	buf := new(bytes.Buffer)
	enc := json.NewEncoder(buf)
	enc.SetEscapeHTML(false)
	err := enc.Encode(v)
	return strings.TrimSpace(buf.String()), err
}

func JsonEncodeToString(v interface{}) string {
	j, err := JsonEncode(v)
	if err != nil {
		log.Err(err, v)
	}
	return j
}
func JsonDecode(data string, v interface{}) error {
	return json.Unmarshal([]byte(data), v)
}

func Base64DecodeString(data string) ([]byte, error) {
	content, err := base64.StdEncoding.DecodeString(data)
	if err != nil {
		content, err = base64.RawStdEncoding.DecodeString(data)
		if err != nil {
			content, err = base64.URLEncoding.DecodeString(data)
		}
	}
	return content, err
}
