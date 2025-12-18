package handler

import (
	"math/rand"
	"minus_screen_api/cache"
	"minus_screen_api/internal/common"
	"minus_screen_api/internal/model"
	"minus_screen_api/internal/server"
	"strconv"
	"strings"
	"time"
)

type BooksHandler struct {
}

// 小说分类
func (h *BooksHandler) Category(ctx *server.Context) (interface{}, error) {
	bc := cache.GetBookCache()
	return bc.Category, nil
}

// 小说排行榜
func (h *BooksHandler) Rankings(ctx *server.Context) (interface{}, error) {
	bc := cache.GetBookCache()
	return bc.Rankings, nil
}

// 搜索
func (h *BooksHandler) SearchBooks(ctx *server.Context) (interface{}, error) {
	req := []common.CheckArgMap{
		{Key: "q", Msg: "缺少 q 参数"},
	}
	err := common.CheckArgRequired(ctx.Args, req...)
	if err != nil {
		return nil, err
	}
	limit := 10
	if ctx.Args.Has("limit") {
		limit, _ = strconv.Atoi(ctx.Args.Get("limit"))
	}
	kw := ctx.Args.Get("q")

	bc := cache.GetBookCache()
	var books []*model.BookInfo
	for _, book := range bc.AllBooks {
		// 模糊搜索 主题 标题 作者
		if strings.Contains(book.Subject, kw) || strings.Contains(book.Title, kw) || strings.Contains(book.Creator, kw) {
			books = append(books, book)
		}
		if len(books) >= limit {
			break
		}
	}

	return books, nil
}

// 分类下的书籍
func (h *BooksHandler) CategoryBooks(ctx *server.Context) (interface{}, error) {
	req := []common.CheckArgMap{
		{Key: "category", Msg: "缺少 category 参数"},
	}
	err := common.CheckArgRequired(ctx.Args, req...)
	if err != nil {
		return nil, err
	}
	bc := cache.GetBookCache()
	books := bc.CategoryBooks[ctx.Args.Get("category")]
	return books, nil
}

// 随机书籍列表
func (h *BooksHandler) ShuffledList(ctx *server.Context) (interface{}, error) {
	limit := 10
	if ctx.Args.Has("limit") {
		limit, _ = strconv.Atoi(ctx.Args.Get("limit"))
	}
	bc := cache.GetBookCache()
	return randomN(bc.AllBooks, limit), nil
}

// 书籍详情（章节）
func (h *BooksHandler) BookDetail(ctx *server.Context) (interface{}, error) {
	req := []common.CheckArgMap{
		{Key: "id", Msg: "缺少 id 参数"},
	}
	err := common.CheckArgRequired(ctx.Args, req...)
	if err != nil {
		return nil, err
	}
	bc := cache.GetBookCache()
	id, _ := strconv.ParseInt(ctx.Args.Get("id"), 10, 64)
	chapters := bc.Chapters[id]
	book := bc.BooksMap[id]
	return map[string]any{
		"book":     book,
		"chapters": chapters,
	}, nil
}

func randomN[T any](arr []T, n int) []T {
	if n > len(arr) {
		n = len(arr)
	}
	r := rand.New(rand.NewSource(time.Now().UnixNano()))
	indexes := r.Perm(len(arr))
	var res []T
	for i := 0; i < n; i++ {
		res = append(res, arr[indexes[i]])
	}
	return res
}
