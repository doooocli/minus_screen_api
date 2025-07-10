package api

import (
	"go.manyji.com/lib/app"
	"go.manyji.com/lib/log"
	"minus_screen_api/handler"
	"minus_screen_api/internal/db"
	"minus_screen_api/internal/server"
	"time"
)

func RegisterAPI() {
	server.RegMod(NewModFinanceApi(handler.NewFinanceHandler()))
	server.RegMod(NewModNewsApi(&handler.NewsHandler{}))
	server.RegMod(NewModAppMkApi(&handler.AppMkHandler{}))
	server.RegMod(NewModWeatherApi(&handler.WeatherHandler{}))
	server.RegMod(NewH5GameAPI(&handler.H5GameHandler{}))
	server.RegMod(NewModConfigApi(&handler.ConfigHandler{}))
	server.RegMod(NewMiniProgramAPI(&handler.MiniProgramHandler{}))
}

func init() {
	db.AfterDbOpen(func() {
		app.AsyncSafe(func() {
			log.Debug("loopRefreshStockLive start......")
			h := &handler.FinanceHandler{}
			for {
				h.LoopRequestStockLive()
				time.Sleep(time.Second * 300)
			}
			log.Err("loopRefreshStockLive stop......")
		})
	})
}

type Mod_API struct{}

func (*Mod_API) API_Ping(ctx *server.Context) string {
	ret := make(map[string]any)
	ret["t"] = time.Now().Unix()
	return ctx.MakeResult(ret)
}
