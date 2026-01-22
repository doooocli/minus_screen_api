package api

import (
    "minus_screen_api/handler"
    "minus_screen_api/internal/server"
)

type ModStationsApi struct {
    handler *handler.StationsHandler
}

// 获取国家地区电台列表
func (h *ModStationsApi) API_GetRegionStations(ctx *server.Context) interface{} {
    result, err := h.handler.GetRegionStations(ctx)
    if err != nil {
        return ctx.MakeErrResult(err.Error())
    }

    return ctx.MakeResult(result)
}

// 搜索电台列表
func (h *ModStationsApi) API_SearchStations(ctx *server.Context) interface{} {
    result, err := h.handler.Search(ctx)
    if err != nil {
        return ctx.MakeErrResult(err.Error())
    }

    return ctx.MakeResult(result)
}

// 获取国家地区列表
func (h *ModStationsApi) API_GetCountries(ctx *server.Context) interface{} {
    result, err := h.handler.GetCountries(ctx)
    if err != nil {
        return ctx.MakeErrResult(err.Error())
    }

    return ctx.MakeResult(result)
}

// 获取电台信息
func (h *ModStationsApi) API_GetStation(ctx *server.Context) interface{} {
    result, err := h.handler.GetStation(ctx)
    if err != nil {
        return ctx.MakeErrResult(err.Error())
    }

    return ctx.MakeResult(result)
}

// 获取电台模块列表
func (h *ModStationsApi) API_GetStationList(ctx *server.Context) interface{} {
    result, err := h.handler.GetStationList(ctx)
    if err != nil {
        return ctx.MakeErrResult(err.Error())
    }

    return ctx.MakeResult(result)
}

// 电台检测
//func (h *ModStationsApi) API_StationCheck(ctx *server.Context) interface{} {
//    result, err := h.handler.StationCheck(ctx)
//    if err != nil {
//        return ctx.MakeErrResult(err.Error())
//    }
//
//    return ctx.MakeResult(result)
//}
