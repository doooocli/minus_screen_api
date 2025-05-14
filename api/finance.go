package api

import (
	"minus_screen_api/handler"
	"minus_screen_api/internal/server"
)

// 股票金融
type ModFinanceApi struct {
	handler *handler.FinanceHandler
}

func NewModFinanceApi(h *handler.FinanceHandler) *ModFinanceApi {
	return &ModFinanceApi{
		handler: h,
	}
}

// 推荐股票列表
func (h *ModFinanceApi) API_GetRecommendTickers(ctx *server.Context) string {

	result, err := h.handler.GetRecommendTickers(ctx)
	if err != nil {
		return ctx.MakeErrResult(err.Error())
	}

	return ctx.MakeResult(result)
}

// 某股票当天实时数据
func (h *ModFinanceApi) API_GetFinanceLiveInfo(ctx *server.Context) string {

	result, err := h.handler.GetFinanceLiveInfo(ctx)
	if err != nil {
		return ctx.MakeErrResult(err.Error())
	}

	return ctx.MakeResult(result)
}

// 某股票某段时间内的数据
func (h *ModFinanceApi) API_GetFinanceList(ctx *server.Context) string {

	result, err := h.handler.GetFinanceList(ctx)
	if err != nil {
		return ctx.MakeErrResult(err.Error())
	}

	return ctx.MakeResult(result)
}
