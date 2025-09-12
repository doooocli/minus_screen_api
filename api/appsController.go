package api

import (
	"minus_screen_api/handler"
	"minus_screen_api/internal/server"
)

type ModAppMkApi struct {
	handler *handler.AppMkHandler
}

func NewModAppMkApi(h *handler.AppMkHandler) *ModAppMkApi {
	return &ModAppMkApi{
		handler: h,
	}
}

//func (h *ModAppMkApi) API_GetAppHtml(ctx *server.Context) string {
//	result, err := h.handler.GetAppHtml(ctx)
//	if err != nil {
//		return ctx.MakeErrResult(err.Error())
//	}
//
//	return ctx.MakeResult(result)
//}

//func (h *ModAppMkApi) API_GetAppInfo(ctx *server.Context) string {
//	result, err := h.handler.GetAppInfo(ctx)
//	if err != nil {
//		return ctx.MakeErrResult(err.Error())
//	}
//
//	return ctx.MakeResult(result)
//}

func (h *ModAppMkApi) API_GetHotAppList(ctx *server.Context) string {
	result, err := h.handler.GetHotAppList(ctx)
	if err != nil {
		return ctx.MakeErrResult(err.Error())
	}

	return ctx.MakeResult(result)
}

type ModAppsApi struct {
	handler *handler.AppsHandler
}

func (h *ModAppsApi) API_GetHotAppList(ctx *server.Context) interface{} {
	result, err := h.handler.GetHotAppList(ctx)
	if err != nil {
		return ctx.MakeErrResult(err.Error())
	}

	return ctx.MakeResult(result)
}
