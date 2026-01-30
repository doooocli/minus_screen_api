package api

import (
	"minus_screen_api/handler"
	"minus_screen_api/internal/server"
)

type ModChannelAd struct {
	handler *handler.ChannelAdHandler
}

func (h *ModChannelAd) API_Config(ctx *server.Context) interface{} {
	result, err := h.handler.Config(ctx)
	if err != nil {
		return ctx.MakeErrResult(err.Error())
	}
	return ctx.MakeResult(result)
}
