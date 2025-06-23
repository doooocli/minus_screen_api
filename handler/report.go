package handler

import (
	"encoding/json"
	"errors"
	"minus_screen_report/internal/mq"
	"minus_screen_report/internal/server"
	"minus_screen_report/pkg/errorMsg"
	"time"
)

type ReportAPIHandler struct {
}

func (h *ReportAPIHandler) Report(ctx *server.Context) (interface{}, error) {

	if !ctx.Args.Has("device_id") || ctx.Args.Get("device_id") == "" {
		return nil, errors.New(errorMsg.ParamError)
	}

	if !ctx.Args.Has("event") || ctx.Args.Get("event") == "" {
		return nil, errors.New(errorMsg.ParamError)
	}

	data, _ := json.Marshal(ctx.Args)
	mq.SendMsg(ScreenReportApiMq, map[string]interface{}{
		"action":    ctx.Args.Get("event"),
		"device_id": ctx.Args.Get("device_id"),
		"time":      time.Now().Unix(),
		"data":      string(data),
	})
	return "ok", nil
}
