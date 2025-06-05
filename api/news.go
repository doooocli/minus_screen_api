package api

import (
	"minus_screen_api/handler"
	"minus_screen_api/internal/server"
)

// 资讯
type ModNewsApi struct {
	handler *handler.NewsHandler
}

func NewModNewsApi(h *handler.NewsHandler) *ModNewsApi {
	return &ModNewsApi{
		handler: h,
	}
}

// 获取精选资讯
func (h *ModNewsApi) API_GetChoiceNews(ctx *server.Context) string {
	result, err := h.handler.GetChoiceNews(ctx)
	if err != nil {
		return ctx.MakeErrResult(err.Error())
	}
	return ctx.MakeResult(result)
}

// 获取资讯列表
func (h *ModNewsApi) API_GetNews(ctx *server.Context) string {
	result, err := h.handler.GetNews(ctx)
	if err != nil {
		return ctx.MakeErrResult(err.Error())
	}
	return ctx.MakeResult(result)
}

// 获取资讯详情
func (h *ModNewsApi) API_GetNewsInfo(ctx *server.Context) string {
	result, err := h.handler.GetNewsInfo(ctx)
	if err != nil {
		return ctx.MakeErrResult(err.Error())
	}
	return ctx.MakeResult(result)
}

// 获取资讯分类
func (h *ModNewsApi) API_GetNewsCate(ctx *server.Context) string {
	result, err := h.handler.GetNewsCate(ctx)
	if err != nil {
		return ctx.MakeErrResult(err.Error())
	}
	return ctx.MakeResult(result)
}
