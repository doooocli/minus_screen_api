package main

import (
	"go.manyji.com/lib/app"
	"go.manyji.com/lib/config"
	"go.manyji.com/lib/log"
	_ "go.manyji.com/lib/log/filelog"
	// _ "go.manyji.com/lib/systemd/autostart"
	"minus_screen_api/api"
	_ "minus_screen_api/internal/db"
	"minus_screen_api/internal/server"
)

var (
	fFilePath = *config.String("file.path", "./static", "文件存储路径")
)

func main() {
	app.Start()
	api.RegisterAPI()
	/*
		//静态资源
		http.HandleFunc("/policy/", func(w http.ResponseWriter, r *http.Request) {
			http.ServeFile(w, r, filepath.Join(fFilePath, r.URL.Path[1:]))
		})*/

	if err := server.Run(); err != nil {
		log.Err("server run failed", err)
	}
}
