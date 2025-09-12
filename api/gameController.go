package api

import (
	"minus_screen_api/handler"
	"minus_screen_api/internal/server"
)

type ModH5GameAPI struct {
	handler *handler.H5GameHandler
}

func NewH5GameAPI(h *handler.H5GameHandler) *ModH5GameAPI {

	return &ModH5GameAPI{
		handler: h,
	}
}

// 推荐股票列表
func (h *ModH5GameAPI) API_GetRecommendGames(ctx *server.Context) string {

	result, err := h.handler.GetRecommendGames(ctx)
	if err != nil {
		return ctx.MakeErrResult(err.Error())
	}

	return ctx.MakeResult(result)
}

type ModGameAPI struct {
	handler *handler.GameHandler
}

func (h *ModGameAPI) API_GetRecommendGames(ctx *server.Context) interface{} {
	result, err := h.handler.GetRecommendGames(ctx)
	if err != nil {
		return ctx.MakeErrResult(err.Error())
	}

	return ctx.MakeResult(result)
}
