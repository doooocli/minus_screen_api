package api

import (
	"minus_screen_report/handler"
	"minus_screen_report/internal/server"
)

func init() {
	server.RegMod(NewModReportAPI(&handler.ReportAPIHandler{}))
}

type Mod_ReportAPI struct {
	handler *handler.ReportAPIHandler
}

func NewModReportAPI(handler *handler.ReportAPIHandler) *Mod_ReportAPI {
	return &Mod_ReportAPI{
		handler: handler,
	}
}

// 数据统计
func (h *Mod_ReportAPI) API_Statistics(ctx *server.Context) string {

	result, err := h.handler.Report(ctx)
	if err != nil {
		return ctx.MakeErrResult(err.Error())
	}

	return ctx.MakeResult(result)
}
