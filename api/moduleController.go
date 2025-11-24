package api

import (
	"minus_screen_api/handler"
	"minus_screen_api/internal/server"
)

type ModConfigApi struct {
	handler *handler.ConfigHandler
}

func NewModConfigApi(h *handler.ConfigHandler) *ModConfigApi {

	return &ModConfigApi{
		handler: h,
	}
}

// 模块配置
func (h *ModConfigApi) API_ModuleConfigList(ctx *server.Context) string {

	result, err := h.handler.GetConfigList(ctx)
	if err != nil {
		return ctx.MakeErrResult(err.Error())
	}

	return ctx.MakeResult(result)
}

// 模块信息
func (h *ModConfigApi) API_ModuleConfigInfo(ctx *server.Context) string {

	result, err := h.handler.GetModuleInfo(ctx)
	if err != nil {
		return ctx.MakeErrResult(err.Error())
	}

	return ctx.MakeResult(result)
}

// 配置项
func (h *ModConfigApi) API_ModuleConfigOption(ctx *server.Context) string {

	result, err := h.handler.GetConfigOption(ctx)
	if err != nil {
		return ctx.MakeErrResult(err.Error())
	}

	return ctx.MakeResult(result)
}

/******* 新版接口 ********/
type ModModuleApi struct {
	handler *handler.ModuleHandler
}

// 模块配置
func (h *ModModuleApi) API_GetModuleSearch(ctx *server.Context) interface{} {
	result, err := h.handler.GetModuleSearch(ctx)
	if err != nil {
		return ctx.MakeErrResult(err.Error())
	}

	return ctx.MakeResult(result)
}

// 模块搜索地址
func (h *ModModuleApi) API_ModuleConfigList(ctx *server.Context) interface{} {

	result, err := h.handler.GetConfigList(ctx)
	if err != nil {
		return ctx.MakeErrResult(err.Error())
	}

	return ctx.MakeResult(result)
}

type ModDiscoverAPI struct {
	handler *handler.DiscoverHandler
}

// 发现模块
func (h *ModDiscoverAPI) API_DiscoverList(ctx *server.Context) interface{} {

	result, err := h.handler.GetDiscoverList(ctx)
	if err != nil {
		return ctx.MakeErrResult(err.Error())
	}

	return ctx.MakeResult(result)
}

type ModTagContentAPI struct {
	handler *handler.TagContentHandler
}

// 获取标签内容列表
func (h *ModTagContentAPI) API_TagContentList(ctx *server.Context) interface{} {
	result, err := h.handler.GetAllTagContentList(ctx)
	if err != nil {
		return ctx.MakeErrResult(err.Error())
	}

	return ctx.MakeResult(result)
}
