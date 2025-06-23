package server

import (
	"encoding/base64"
	"fmt"
	libcom "minus_screen_report/internal/server/com"
	"minus_screen_report/pkg/crypto"
	"minus_screen_report/pkg/lib/log"
	"minus_screen_report/pkg/lib/util"
	"minus_screen_report/pkg/lib/util/convert"
	"net/http"
	"net/url"
	"strconv"
	"time"
)

func createLoginToken(uid int, secret string) string {
	t := util.PadLeft(strconv.FormatInt(time.Now().Unix(), 16), 10, '0')
	u := strconv.FormatInt(int64(uid), 16)
	s := libcom.GetMD5(t + u + secret)
	return t + s + u
}

type loginToken struct {
	Uid      int    `json:"uid"`
	DeviceId string `json:"device_id"`
	Email    string `json:"email"`
	UniqueId string `json:"unique_id"`
}

func GetLoginInfo(r *http.Request) *loginToken {
	token := r.Header.Get("Auth-Token")
	if token == "" {
		return nil
	}
	decodeString, _ := base64.StdEncoding.DecodeString(token)
	decodeValue, err := crypto.AesDecrypt([]byte(AesKey), []byte(AesKey), decodeString)
	if err != nil {
		log.Err(fmt.Sprintf("GetLoginInfo AesDecrypt 错误 value[%v] decodeValue[%v] %+v", token, decodeValue, err))
		return nil
	}

	rr, _ := url.ParseQuery(string(decodeValue))
	return &loginToken{
		Uid:      convert.Atoi(rr.Get("uid")),
		DeviceId: rr.Get("deviceId"),
		Email:    rr.Get("email"),
		UniqueId: rr.Get("uniqueId"),
	}
}

const (
	pwdSecret = "u%FZb8B!cGDyIPE6SUn%eFM$K%pB@UOz"
)

func handleLogin(w http.ResponseWriter, r *http.Request) {
	//w.Header().Set("Access-Control-Allow-Origin", "*")
	//r.ParseForm()
	//log.Debug("req =>", "login", r.PostForm.Encode())
	//_info, err := func() (*loginToken, error) {
	//	r.ParseForm()
	//	account := r.PostForm.Get("account")
	//	password := libcom.GetMD5(r.PostForm.Get("password") + pwdSecret)
	//	udata := user.GetUserDataByAccount(account)
	//	if udata == nil {
	//		return nil, errors.New("账户有误")
	//	}
	//	if udata.Password != password {
	//		return nil, errors.New("账号或者密码错误")
	//	}
	//	token := createLoginToken(udata.Uid, udata.Password)
	//	return &loginToken{
	//		Uid:         udata.Uid,
	//		Token:       token,
	//		ChannelId:   udata.ChannelId,
	//		ChannelName: udata.ChannelName,
	//		CountryCode: udata.CountryCode,
	//	}, nil
	//}()
	//var ret string
	//if err != nil {
	//	ret = "{\"Code\":1000,\"ErrMsg\":\"" + err.Error() + "\"}"
	//} else {
	//	b, _ := json.Marshal(_info)
	//	ret = "{\"Code\":0,\"Data\":" + string(b) + "}"
	//}
	//log.Debug("req <=", "login", ret)
	//w.Write([]byte(ret))

}
