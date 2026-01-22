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

// 搜索股票信息
func (h *ModFinanceApi) API_SearchFinance(ctx *server.Context) string {
    // log.Debug("API_SearchFinance")
    result, err := h.handler.SearchFinance(ctx)
    if err != nil {
        return ctx.MakeErrResult(err.Error())
    }

    return ctx.MakeResult(result)
}

// 推荐股票列表
func (h *ModFinanceApi) API_GetRecommendSymbol(ctx *server.Context) string {
    // log.Debug("API_GetRecommendSymbol")
    result, err := h.handler.GetRecommendTickers(ctx)
    if err != nil {
        return ctx.MakeErrResult(err.Error())
    }

    return ctx.MakeResult(result)
}

// 某股票的不同周期的数据
func (h *ModFinanceApi) API_GetFinanceInfo(ctx *server.Context) string {
    // log.Debug("API_GetFinanceInfo")
    result, err := h.handler.GetFinanceInfoByPeriod(ctx)
    if err != nil {
        return ctx.MakeErrResult(err.Error())
    }

    return ctx.MakeResult(result)
}

// 某股票当天实时数据
func (h *ModFinanceApi) API_GetFinanceLive(ctx *server.Context) string {
    // log.Debug("API_GetFinanceLive")
    result, err := h.handler.GetFinanceLiveInfo(ctx)
    if err != nil {
        return ctx.MakeErrResult(err.Error())
    }

    return ctx.MakeResult(result)
}

/*
// 某股票某段时间某区间的历史数据
func (h *ModFinanceApi) API_GetFinanceHistory(ctx *server.Context) string {

	result, err := h.handler.GetFinanceList(ctx)
	if err != nil {
		return ctx.MakeErrResult(err.Error())
	}

	return ctx.MakeResult(result)
}*/

// 某股票是否存在近期数据
func (h *ModFinanceApi) API_CheckFinanceData(ctx *server.Context) string {

    result, err := h.handler.CheckFinanceData(ctx)
    if err != nil {
        return ctx.MakeErrResult(err.Error())
    }

    return ctx.MakeResult(result)
}

type ModStockApi struct {
    handler *handler.StockHandler
}

// 推荐股票列表
func (h *ModStockApi) API_GetRecommendSymbol(ctx *server.Context) interface{} {
    result, err := h.handler.GetRecommendTickers(ctx)
    if err != nil {
        return ctx.MakeErrResult(err.Error())
    }

    return ctx.MakeResult(result)
}

// 搜索股票信息
func (h *ModStockApi) API_SearchFinance(ctx *server.Context) interface{} {
    // log.Debug("API_SearchFinance")
    result, err := h.handler.SearchStock(ctx)
    if err != nil {
        return ctx.MakeErrResult(err.Error())
    }

    return ctx.MakeResult(result)
}
