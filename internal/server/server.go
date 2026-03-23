package server

import (
	"compress/gzip"
	"go.manyji.com/lib/config"
	"go.manyji.com/lib/formatStruct"
	"go.manyji.com/lib/json"
	"go.manyji.com/lib/log"
	netip "go.manyji.com/lib/net/ip"
	libcom "minus_screen_api/internal/server/com"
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
	http.HandleFunc("/V1/", handleHttp_V1)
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
	log.Debug(ip, "|req =>", context.Uid, api, r.PostForm.Encode())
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
		if context.DeviceId != "" {
			ret = fn(context)
		} else {
			ret = context.MakeErrResult("DeviceIdNotFound")
		}
	}
	//log.Debug("req <=", context.Uid, api, ret)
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

func handleHttp_V1(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Access-Control-Allow-Headers", "Auth-Token")
	if !strings.HasPrefix(r.URL.Path, *fPathRoot) {
		http.NotFound(w, r)
		return
	}
	ss := strings.Split(r.URL.Path[len(*fPathRoot):], "/")
	mod := ss[0]
	api := ""
	if len(ss) > 1 {
		mod = strings.Join(ss[:len(ss)-1], "/")
		api = ss[len(ss)-1]
	}

	if r.Method != http.MethodPost {
		w.Write([]byte("{\"Code\":5000,\"ErrMsg\":\"POST ONLY\"}"))
		return
	}

	if err := r.ParseForm(); err != nil {
		w.Write([]byte("{\"Code\":5000,\"ErrMsg\":\"" + err.Error() + "\"}"))
		return
	}
	m, ok := modsV1[mod]
	if !ok {
		http.NotFound(w, r)
		return
	}
	fn, ok := m.apis[api]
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
	log.Debug(ip, "|req =>", context.Uid, api, r.PostForm.Encode())
	var ret interface{}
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
		if context.DeviceId != "" {
			ret = fn(context)
		} else {
			ret = context.MakeErrResult("DeviceIdNotFound")
		}
	}
	////log.Debug("req <=", context.Uid, api, ret)
	//b := []byte(ret)
	//ret = fn(context)
	if ret == nil {
		return
	}
	if err, ok := ret.(error); ok {
		log.Err(r.URL.Path, err)
		w.WriteHeader(http.StatusForbidden)
		w.Write([]byte(err.Error()))
		return
	}
	var b []byte
	switch v := ret.(type) {
	case string:
		b = []byte(v)
	default:
		b, _ = json.Marshal(v)
	}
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

var (
	modsV1  = map[string]*ModV1{}
	modList []*ModV1
)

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

func (t *BatchModTree) deepRegMod(parent string) {
	modName := parent + "/" + t.Name
	if parent == "" {
		modName = t.Name
	}
	RegModV1(&ModV1{
		Obj:    t.Obj,
		Name:   modName,
		Parent: parent,
	})
	if len(t.Children) > 0 {
		for _, mod := range t.Children {
			mod.deepRegMod(modName)
		}
	}
}

type BatchModTree struct {
	Obj      interface{}
	Name     string
	Children []*BatchModTree
}

type Mod struct {
	apis map[string]func(*Context) string
}

type ModV1 struct {
	Obj    interface{} `json:"-"`
	Name   string
	Parent string `json:"-"`
	apis   map[string]func(*Context) interface{}
}

func RegModV1(mod *ModV1) {
	if _, ok := modsV1[mod.Name]; ok {
		log.Fatal("duplicate mod " + mod.Name)
	}

	mod.apis = map[string]func(*Context) interface{}{}
	if mod.Obj != nil {
		t := reflect.TypeOf(mod.Obj)
		v := reflect.ValueOf(mod.Obj)
		for i := 0; i < t.NumMethod(); i++ {
			mname := t.Method(i).Name
			if strings.HasPrefix(mname, "API_") {
				apiName := mname[4:]
				if api, ok := v.Method(i).Interface().(func(*Context) interface{}); ok {
					mod.apis[apiName] = api
				}
			}
		}
	}
	modsV1[mod.Name] = mod
	modList = append(modList, mod)
}

func BatchRegModTree(mods *BatchModTree) {
	mods.deepRegMod("")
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
