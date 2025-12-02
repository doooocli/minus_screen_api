package api

import (
	"minus_screen_api/handler"
	"minus_screen_api/internal/common"
	"minus_screen_api/internal/server"
)

type ModFormSubmitApi struct {
	handler *handler.FormSubmitHandler
}

// 官网邮箱表单上报
func (h *ModFormSubmitApi) API_EmailSubmit(ctx *server.Context) interface{} {
	// 参数校验
	req := []common.CheckArgMap{
		{Key: "email", Msg: "请输入Email"},
	}
	err := common.CheckArgRequired(ctx.Args, req...)
	if err != nil {
		return ctx.MakeErrResult(err.Error())
	}

	result, err := h.handler.EmailSubmit(ctx)
	if err != nil {
		return ctx.MakeErrResult(err.Error())
	}
	return ctx.MakeResult(result)
}
