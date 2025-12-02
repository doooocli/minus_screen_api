package handler

import (
	"go.manyji.com/lib/formatStruct"
	"minus_screen_api/cache"
	"minus_screen_api/internal/db"
	"minus_screen_api/internal/model"
	"minus_screen_api/internal/server"
	"time"
)

type FormSubmitHandler struct {
}

func (h *FormSubmitHandler) EmailSubmit(ctx *server.Context) (interface{}, error) {
	ok, err := cache.FormSubmitDebounce("email", ctx.Args.Get("_ip"))
	if err != nil {
		return nil, err
	}
	if ok {
		// 写入数据库
		parseData := formatStruct.ParseStructFields(&model.FormSubmit{
			Email:       ctx.Args.Get("email"),
			IP:          ctx.Args.Get("_ip"),
			UA:          ctx.Http.Request.UserAgent(),
			CreatedTime: time.Now().Unix(),
		}, "id")
		sql, values := parseData.FormatAddSqlNoArgs("form_submit")
		_, err = db.DB().Exec(sql, values...)
		if err != nil {
			return "fail", err
		}
	}

	return "ok", nil
}
