package api

import (
	"minus_screen_api/handler"
	"minus_screen_api/internal/server"
)

type ModBooks struct {
	handler *handler.BooksHandler
}

// 小说分类
func (h *ModBooks) API_Category(ctx *server.Context) interface{} {
	result, err := h.handler.Category(ctx)
	if err != nil {
		return ctx.MakeErrResult(err.Error())
	}
	return ctx.MakeResult(result)
}

// 小说排行榜
func (h *ModBooks) API_Rankings(ctx *server.Context) interface{} {
	result, err := h.handler.Rankings(ctx)
	if err != nil {
		return ctx.MakeErrResult(err.Error())
	}
	return ctx.MakeResult(result)
}

func (h *ModBooks) API_SearchBooks(ctx *server.Context) interface{} {
	result, err := h.handler.SearchBooks(ctx)
	if err != nil {
		return ctx.MakeErrResult(err.Error())
	}
	return ctx.MakeResult(result)
}

// 分类下的书籍
func (h *ModBooks) API_CategoryBooks(ctx *server.Context) interface{} {
	result, err := h.handler.CategoryBooks(ctx)
	if err != nil {
		return ctx.MakeErrResult(err.Error())
	}
	return ctx.MakeResult(result)
}

// 随机书籍列表
func (h *ModBooks) API_ShuffledList(ctx *server.Context) interface{} {
	result, err := h.handler.ShuffledList(ctx)
	if err != nil {
		return ctx.MakeErrResult(err.Error())
	}
	return ctx.MakeResult(result)
}

// 书籍详情（章节）
func (h *ModBooks) API_BookDetail(ctx *server.Context) interface{} {
	result, err := h.handler.BookDetail(ctx)
	if err != nil {
		return ctx.MakeErrResult(err.Error())
	}
	return ctx.MakeResult(result)
}
