package api

import "minus_screen_api/handler"

// 资讯
type ModNewsApi struct {
	handler *handler.NewsHandler
}

func NewModNewsApi(h *handler.NewsHandler) *ModNewsApi {
	return &ModNewsApi{
		handler: h,
	}
}
