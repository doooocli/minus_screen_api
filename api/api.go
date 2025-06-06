package api

import (
	"minus_screen_api/handler"
	"minus_screen_api/internal/server"
	"time"
)

func RegisterAPI() {
	server.RegMod(NewModFinanceApi(&handler.FinanceHandler{}))
	server.RegMod(NewModNewsApi(&handler.NewsHandler{}))
	server.RegMod(NewModAppMkApi(&handler.AppMkHandler{}))
	server.RegMod(NewModWeatherApi(&handler.WeatherHandler{}))
	server.RegMod(NewH5GameAPI(&handler.H5GameHandler{}))
<<<<<<< HEAD
=======
	server.RegMod(NewModConfigApi(&handler.ConfigHandler{}))
>>>>>>> cf1f2b0a05c2739d1e51d2db70736da0724f127d
}

type Mod_API struct{}

func (*Mod_API) API_Ping(ctx *server.Context) string {
	ret := make(map[string]any)
	ret["t"] = time.Now().Unix()
	return ctx.MakeResult(ret)
}
