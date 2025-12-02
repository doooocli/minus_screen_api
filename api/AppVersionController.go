package api

import (
	"minus_screen_api/handler"
	"minus_screen_api/internal/server"
)

type ModAppVersionApi struct {
	handler *handler.AppVersionHandler
}

func (h *ModAppVersionApi) API_CheckAppVersion(ctx *server.Context) interface{} {
	result, err := h.handler.CheckAppVersion(ctx)
	if err != nil {
		return ctx.MakeErrResult(err.Error())
	}

	return ctx.MakeResult(result)
}

// app补丁检测
func (h *ModAppVersionApi) API_CheckAppPatch(ctx *server.Context) interface{} {
	result, err := h.handler.CheckAppPatch(ctx)
	if err != nil {
		return ctx.MakeErrResult(err.Error())
	}

	return ctx.MakeResult(result)
}
