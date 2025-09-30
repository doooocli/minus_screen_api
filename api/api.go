package api

import (
    "go.manyji.com/lib/app"
    "go.manyji.com/lib/config"
    "go.manyji.com/lib/log"
    "minus_screen_api/handler"
    "minus_screen_api/internal/db"
    "minus_screen_api/internal/server"
    "time"
)

var (
    loopRefresh     = *config.Bool("refresh.stock.enable", true, "是否定时 Refresh Stock Live")
    refreshInterval = *config.Int64("refresh.stock.interval", 600, "Refresh Stock Live 频率（秒）")
)

func RegisterAPI() {
    server.RegMod(NewModFinanceApi(handler.NewFinanceHandler()))
    server.RegMod(NewModNewsApi(&handler.NewsHandlerOld{}))
    server.RegMod(NewModAppMkApi(&handler.AppMkHandler{}))
    server.RegMod(NewModWeatherApi(&handler.WeatherHandler{}))
    server.RegMod(NewH5GameAPI(&handler.H5GameHandler{}))
    server.RegMod(NewModConfigApi(&handler.ConfigHandler{}))
    server.RegMod(NewMiniProgramAPI(&handler.MiniProgramHandler{}))
}

func init() {
    db.AfterDbOpen(func() {
        app.AsyncSafe(func() {
            if loopRefresh {
                log.Debug("loopRefreshStockLive start......")
                h := &handler.FinanceHandler{}
                for {
                    time.Sleep(time.Duration(refreshInterval) * time.Second)
                    h.LoopRequestStockLive()
                }
                log.Err("loopRefreshStockLive stop......")
            }
        })
    })
    // API版本管理
    initVersion()
}

func initVersion() {
    server.BatchRegModTree(
        &server.BatchModTree{
            Name: "V1",
            Children: []*server.BatchModTree{
                {Obj: &ModAppsApi{}, Name: "apps"},
                {Obj: &ModNewsApi{}, Name: "news"},
                {Obj: &ModModuleApi{}, Name: "module"},
                {Obj: &ModViewpagerApi{}, Name: "viewpager"},
                {Obj: &ModGameAPI{}, Name: "game"},
                {Obj: &ModDiscoverAPI{}, Name: "discover"},
                {Obj: &ModStockApi{}, Name: "stock"},
                {Obj: &ModMiniProgramTemplateAPI{}, Name: "mini_program"},
                {Obj: &ModAppVersionApi{}, Name: "app"},
            },
        },
    )
}

type Mod_API struct{}

func (*Mod_API) API_Ping(ctx *server.Context) string {
    ret := make(map[string]any)
    ret["t"] = time.Now().Unix()
    return ctx.MakeResult(ret)
}
