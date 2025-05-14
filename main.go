package main

import (
	"go.manyji.com/lib/app"
	"go.manyji.com/lib/log"
	//_ "go.manyji.com/lib/log/filelog"
	_ "go.manyji.com/lib/systemd/autostart"
	"minus_screen_api/api"

	_ "minus_screen_api/internal/db"
	"minus_screen_api/internal/server"
)

func main() {
	app.Start()
	api.RegisterAPI()
	if err := server.Run(); err != nil {
		log.Err("server run failed", err)
	}
}
