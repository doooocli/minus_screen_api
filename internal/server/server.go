package server

import (
	"compress/gzip"
	libcom "minus_screen_report/internal/server/com"
	"minus_screen_report/pkg/lib/config"
	"minus_screen_report/pkg/lib/formatStruct"
	"minus_screen_report/pkg/lib/log"
	netip "minus_screen_report/pkg/lib/net/ip"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"reflect"
	"strconv"
	"strings"
)

var (
	fPort          = config.Int("server.port", 8083, "http port")
	fWebRoot       = config.String("web.root", filepath.Join(filepath.Dir(os.Args[0]), "../www"), "web root")
	fWebStatic     = config.Strings("web.static", []string{"static", "resource", "policy"}, "web static dirs")
	fFilePath      = config.String("file.path", "/data/white_noise", "文件存储路径")
	relaxSleepPath = config.String("file.relaxsleep", "/data/www", "文件存储路径")
	fPathRoot      = config.String("web.pathroot", "/", "path root")
	fGzipThreshold = config.Int("gzip.threshold", 2048, "返回大于多少字节时开启gzip压缩")
	fGzipLevel     = config.Int("gzip.level", gzip.DefaultCompression, "gzip压缩等级")
	fWebVersion    = config.String("web.version", "", "web version")
)

func Run() error {
	http.HandleFunc("/", handleHttp)
	for _, p := range *fWebStatic {
		if p != "" {
			http.HandleFunc("/"+p+"/", func(w http.ResponseWriter, r *http.Request) {
				http.ServeFile(w, r, filepath.Join(*fFilePath, r.URL.Path[1:]))
			})
		}
	}

	//资源
	http.HandleFunc("/relaxsleep/", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFile(w, r, filepath.Join(*relaxSleepPath, r.URL.Path[1:]))
	})

	sv := &http.Server{Addr: ":" + strconv.Itoa(*fPort)}
	sv.SetKeepAlivesEnabled(false)
	return sv.ListenAndServe()
}

func handleHttp(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Access-Control-Allow-Headers", "Auth-Token")
	if !strings.HasPrefix(r.URL.Path, *fPathRoot) {
		http.NotFound(w, r)
		return
	}
	ss := strings.Split(r.URL.Path[len(*fPathRoot):], "/")
	api := ss[0]
	if api == "" {
		//handleIndex(w, r)
		return
	}

	if r.Method != http.MethodPost {
		w.Write([]byte("{\"Code\":5000,\"ErrMsg\":\"POST ONLY\"}"))
		return
	}

	if err := r.ParseForm(); err != nil {
		w.Write([]byte("{\"Code\":5000,\"ErrMsg\":\"" + err.Error() + "\"}"))
		return
	}
	fn, ok := mods.apis[api]
	if !ok {
		w.Write([]byte("{\"Code\":4001,\"ErrMsg\":\"APINotFound\"}"))
		return
	}
	context := &Context{
		Http: &ContextHttp{w, r},
	}
	if userInfo := GetLoginInfo(r); userInfo != nil {
		context.Uid = userInfo.Uid
		context.DeviceId = userInfo.DeviceId
	}

	if formatStruct.InStringArray(api, []string{"FeedBackData"}) {
		err := r.ParseMultipartForm(32 << 20)
		if err != nil {
			w.Write([]byte("{\"Code\":4000,\"ErrMsg\":\"parse form wrong\"}"))
			return
		}
		context.Args = libcom.ParsePostForm(r.MultipartForm.Value)
	} else {
		context.Args = libcom.ParsePostForm(r.PostForm)
	}

	context.Api = api
	ip := RemoteIP(r)
	context.Args.Add("_ip", ip)
	log.Debug("req =>", context.Uid, api, r.PostForm.Encode())
	var ret string
	if code := context.checkSigByToken(); code < 0 {
		if code == -1 {
			ret = context.MakeErrResult("CheckSigFailed")
		} else if code == -3 {
			ret = context.MakeErrResult("SigTimeExpired")
		} else if code == -2 {
			ret = context.MakeErrResult("ParamError")
		} else if code == -4 {
			ret = context.MakeErrResult("TokenError")
		}
	} else {
		ret = fn(context)
		/*if context.DeviceId != "" {
			ret = fn(context)
		} else {
			ret = context.MakeErrResult("DeviceIdNotFound")
		}*/
	}
	log.Debug("req <=", context.Uid, api, ret)
	b := []byte(ret)
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	if len(b) > *fGzipThreshold && *fGzipLevel != gzip.NoCompression && strings.Contains(r.Header.Get("Accept-Encoding"), "gzip") {
		w.Header().Set("Content-Encoding", "gzip")
		gw, _ := gzip.NewWriterLevel(w, *fGzipLevel)
		defer gw.Close()
		gw.Write(b)
	} else {
		w.Write(b)
	}
}

var mods = &Mod{apis: map[string]func(ctx *Context) string{}}

func RegMod(mod interface{}) {
	t := reflect.TypeOf(mod)
	v := reflect.ValueOf(mod)

	//m := &Mod{apis: map[string]func(ctx *Context) string{}}
	for i := 0; i < t.NumMethod(); i++ {
		mname := t.Method(i).Name
		if strings.HasPrefix(mname, "API_") {
			mods.apis[mname[4:]] = v.Method(i).Interface().(func(*Context) string)
		}
	}
	//mods = m
}

type Mod struct {
	apis map[string]func(*Context) string
}

func RemoteIP(r *http.Request) string {
	if s := r.Header.Get("X-Forwarded-For"); s != "" {
		ss := strings.Split(s, ", ")
		if ip := ss[0]; !netip.IsLocalIP(ip) {
			return ss[0]
		}
	}
	ip, _, _ := net.SplitHostPort(r.RemoteAddr)
	return ip
}
