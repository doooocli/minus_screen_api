package server

import (
	"encoding/base64"
	"fmt"
	libcom "minus_screen_report/internal/server/com"
	"minus_screen_report/pkg/crypto"
	"minus_screen_report/pkg/errorMsg"
	"minus_screen_report/pkg/lib/config"
	"minus_screen_report/pkg/lib/log"
	"minus_screen_report/pkg/lib/util/convert"
	"net/http"
	"net/url"
	"sort"
	"strconv"
	"strings"
	"time"
)

var (
	DEBUG = *config.Bool("debug.enable", false, "debug 模式")
)

const (
	AesKey = "oOW85OvBAyq4irlu"
)

type Context struct {
	Uid  int
	Api  string
	Args libcom.ReqArgs
	Http *ContextHttp

	DeviceId       string
	Channel        string //渠道
	AppVersionCode string //app版本号
}

type ContextHttp struct {
	ResponseWriter http.ResponseWriter
	Request        *http.Request
}

func (this *Context) checkSigByToken() int {
	return 1
	token := AesKey
	if this.Uid != 0 {
		token = this.Http.Request.Header.Get("Auth-Token")
	}
	sig := this.Args.Get("sig")
	if sig == "" {
		return -2
	}
	this.Args.Del("sig")
	if this.Args.Get("t") == "" {
		return -2
	}
	t, err := strconv.ParseInt(this.Args.Get("t"), 10, 64)
	if err != nil {
		return -2
	}
	diff := t - time.Now().Unix()
	if diff < 0 {
		diff *= -1
	}
	if diff > 600 {
		return -3
	}

	keys := []string{}
	for key := range this.Args {
		if strings.HasPrefix(key, "_") {
			continue
		}
		keys = append(keys, key)
	}
	sort.Strings(keys)

	s := this.Api
	for _, key := range keys {
		value := strings.Trim(this.Args.Get(key), `"`)
		if key == "param" {
			// 解密
			de, err := base64.StdEncoding.DecodeString(value)
			decodeValue, err := crypto.AesDecrypt([]byte(AesKey), []byte(AesKey), de)
			if err != nil {
				log.Err(fmt.Sprintf("AesDecrypt 错误 value[%v] decodeValue[%v] %+v", value, decodeValue, err))
				return -2
			}
			rr, _ := url.ParseQuery(string(decodeValue))
			if this.DeviceId == "" {
				this.DeviceId = rr.Get("deviceId")
			}

			this.Channel = rr.Get("ch")
			this.AppVersionCode = rr.Get("appVersionCode")
		}
		s += key + "=" + value
	}

	s += token
	if strings.Trim(sig, `"`) != libcom.GetMD5Upper(s) {
		log.Err(fmt.Sprintf("签名有误 参数str:%v 客户端sig:%v 服务端sig:%v", s, sig, libcom.GetMD5Upper(s)))
		return -1
	}
	return 1
}

func (this *Context) MakeResult(data ...interface{}) string {
	result := make(map[string]interface{})
	result["Code"] = 0
	if len(data) > 0 {
		if len(data) == 1 {
			result["Data"] = data[0]
		} else {
			result["Data"] = data
		}
	}
	j, err := libcom.JsonEncode(result)
	if err != nil {
		return this.MakeErrResult("serverInternalError", err.Error())
	}
	return j
}

func (this *Context) MakeErrResult(err string, ext ...interface{}) string {
	result := make(map[string]interface{})
	result["Code"] = errorMsg.GetErrCode(err)
	result["ErrMsg"] = errorMsg.GetErrTipName(err)

	if len(ext) > 0 {
		for i, m := range ext {
			k := "ErrExtMsg"
			if i > 0 {
				k += strconv.Itoa(i)
			}
			result[k] = m
		}
	}
	j, _ := libcom.JsonEncode(result)
	return j
}

func (this *Context) CheckParamEmpty(args ...string) bool {
	for _, arg := range args {
		if this.Args.Get(arg) == "" {
			return false
		}
	}
	return true
}

func (this *Context) ParseMsgData(postDatas map[string]any) map[string]any {
	msgDatas := map[string]any{
		"Action": this.Api,
		"Uid":    this.Uid,
		"IP":     this.Args.Get("_ip"),
		"T":      time.Now().Unix(),
	}
	if this.Args.Get("uuid") != "" {
		msgDatas["UUid"] = convert.Atoi(crypto.AesDecrypt_hex(this.Args.Get("uuid")))
	}
	if len(postDatas) > 0 {
		for k, v := range postDatas {
			msgDatas[strings.ToTitle(k)] = v
		}
	}
	return msgDatas
}
