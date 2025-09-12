package api

import (
	"minus_screen_api/handler"
	"minus_screen_api/internal/server"
)

type ModViewpagerApi struct {
	handler *handler.ViewpagerHandler
}

func (h *ModViewpagerApi) API_GetViewpagerList(ctx *server.Context) interface{} {
	result, err := h.handler.GetViewpagerList(ctx)
	if err != nil {
		return ctx.MakeErrResult(err.Error())
	}

	return ctx.MakeResult(result)
}
