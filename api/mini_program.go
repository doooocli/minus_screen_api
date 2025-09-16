package api

import (
	"minus_screen_api/handler"
	"minus_screen_api/internal/server"
)

type ModMiniProgramAPI struct {
	handler *handler.MiniProgramHandler
}

func NewMiniProgramAPI(h *handler.MiniProgramHandler) *ModMiniProgramAPI {

	return &ModMiniProgramAPI{
		handler: h,
	}
}

// 推荐小程序列表
func (h *ModMiniProgramAPI) API_GetMiniPrograms(ctx *server.Context) string {

	result, err := h.handler.GetRecommendPrograms(ctx)
	if err != nil {
		return ctx.MakeErrResult(err.Error())
	}

	return ctx.MakeResult(result)
}

type ModMiniProgramTemplateAPI struct {
	handler *handler.MiniProgramTemplateHandler
}

// 推荐小程序列表 V1接口
func (h *ModMiniProgramTemplateAPI) API_GetMiniPrograms(ctx *server.Context) interface{} {
	result, err := h.handler.GetRecommendPrograms(ctx)
	if err != nil {
		return ctx.MakeErrResult(err.Error())
	}

	return ctx.MakeResult(result)
}
