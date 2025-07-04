package handler

import (
	"errors"
	"fmt"
	"go.manyji.com/lib/config"
	"go.manyji.com/lib/formatStruct"
	"go.manyji.com/lib/log"
	"go.manyji.com/lib/util/convert"
	"math/rand"
	"minus_screen_api/cache"
	"minus_screen_api/internal/db"
	"minus_screen_api/internal/model"
	"minus_screen_api/internal/server"
	"minus_screen_api/pkg/errorMsg"
	"strings"
	"time"
)

type NewsHandler struct {
}

var (
	newsDomain = *config.String("news.domain", "http://192.168.1.30:10920", "新闻详情页")
)

// 获取精选资讯
func (h *NewsHandler) GetChoiceNews(ctx *server.Context) (interface{}, error) {
	var (
		num    = 5
		module = 1
		lang   = "en"
	)
	if ctx.Args.Has("num") && ctx.Args.Get("num") != "" {
		num = convert.Atoi(ctx.Args.Get("num"))
	}
	if ctx.Args.Has("module") && ctx.Args.Get("module") != "" {
		module = convert.Atoi(ctx.Args.Get("module"))
	}
	if ctx.Args.Has("lang") && ctx.Args.Get("lang") != "" {
		lang = ctx.Args.Get("lang")
	}
	langId, _ := cache.GetLang(lang)
	list, err := cache.GetChoiceNewsCache(module, langId)
	if err != nil {
		return nil, errors.New(errorMsg.DataError)
	}
	if num >= len(list) {
		return map[string]interface{}{
			"list": list,
		}, nil
	}
	randArr := randomNumbers(0, len(list)-1, num)
	result := []*model.NewsData{}
	for _, i := range randArr {
		item := list[i]
		item.Views, _ = cache.GetNewsViewsCache(item.Id)
		result = append(result, item)
	}
	return map[string]interface{}{
		"list": result,
	}, nil
}

// 生成随机数数组
func randomNumbers(min, max, n int) []int {
	if max <= min || n <= 0 || n > max-min {
		return []int{}
	}
	result := make([]int, 0, n)
	seen := make(map[int]struct{}) // 记录已生成的数字
	rng := rand.New(rand.NewSource(time.Now().UnixNano()))
	for len(result) < n {
		num := min + rng.Intn(max-min)
		if _, exists := seen[num]; exists {
			continue // 重复则跳过
		}
		seen[num] = struct{}{}
		result = append(result, num)
	}
	return result
}

// 获取资讯列表
func (h *NewsHandler) GetNews(ctx *server.Context) (interface{}, error) {
	var (
		pageIndex = 1
		pageSize  = 30
		conds     = []string{
			"n.status = 2",
			"n.deleted = 0",
		}
	)
	if ctx.Args.Has("page_index") && ctx.Args.Get("page_index") != "" {
		pageIndex = convert.Atoi(ctx.Args.Get("page_index"))
	}
	if ctx.Args.Has("page_size") && ctx.Args.Get("page_size") != "" {
		pageSize = convert.Atoi(ctx.Args.Get("page_size"))
	}
	if ctx.Args.Has("source_id") && ctx.Args.Get("source_id") != "" {
		conds = append(conds, fmt.Sprintf("n.source_id = %s", ctx.Args.Get("source_id")))
	}
	count := 0
	db.DB().QueryRow(fmt.Sprintf("SELECT COUNT(*) as count FROM `news` as n INNER JOIN `news_source` as s ON n.source_id = s.id AND s.status = 1 WHERE %v", strings.Join(conds, " AND "))).Scan(&count)
	var (
		querySQL = fmt.Sprintf("SELECT "+formatStruct.ParseStructFields(&model.NewsData{}, "n.content").ColsToString()+
			" FROM news as n INNER JOIN news_source as s ON n.source_id = s.id AND s.status = 1 "+
			"WHERE %v  ORDER BY n.published DESC LIMIT ? OFFSET ?", strings.Join(conds, " AND "))
	)
	row, err := db.DB().Query(querySQL, pageSize, (pageIndex-1)*pageSize)
	if err != nil {
		log.Err(fmt.Sprintf("GetNews %+v %+v", querySQL, err))
		return nil, errors.New(errorMsg.DataError)
	}
	defer row.Close()
	list := []*model.NewsData{}
	desLen := 300
	for row.Next() {
		info := &model.NewsData{}
		if err := row.Scan(formatStruct.ParseStructFields(info, "n.content").GetPtrs()...); err != nil {
			log.Err(fmt.Sprintf("%v  %+v", querySQL, err))
			continue
		}
		info.Views, _ = cache.GetNewsViewsCache(info.Id)
		info.Link = fmt.Sprintf("%s%s%d", newsDomain, "/detail?id=", info.Id)
		// 截取简介
		runes := []rune(info.Description)
		info.Description = string(runes)
		if len(runes) > desLen {
			info.Description = string(runes[:desLen])
		}
		list = append(list, info)
	}
	return map[string]interface{}{
		"list":  list,
		"total": count,
	}, nil
}

// 获取资讯详情
func (h *NewsHandler) GetNewsInfo(ctx *server.Context) (interface{}, error) {
	if !ctx.Args.Has("id") || ctx.Args.Get("id") == "" {
		return nil, errors.New(errorMsg.ParamError)
	}
	info := &model.NewsData{}
	querySql := "SELECT " + formatStruct.ParseStructFields(&model.NewsData{}).ColsToString() + " FROM `news` as n WHERE n.id = ?"
	row := db.DB().QueryRow(querySql, ctx.Args.Get("id"))
	err := row.Scan(formatStruct.ParseStructFields(info).GetPtrs()...)
	if err != nil {
		log.Err(fmt.Sprintf("GetNewsInfo %v  %v %+v", querySql, ctx.Args.Get("id"), err))
		return nil, errors.New(errorMsg.DataError)
	}
	//访问量加1
	err = cache.SaveNewsViewCache(info.Id)
	if err != nil {
		log.Err(fmt.Sprintf("NewsViewCacheData  %v  %+v", ctx.Args.Get("id"), err))
	}
	info.Views, _ = cache.GetNewsViewsCache(info.Id)
	info.Link = fmt.Sprintf("%s%s%d", newsDomain, "/detail?id=", info.Id)
	return map[string]interface{}{
		"info": info,
	}, nil
}

// 获取资讯分类
func (h *NewsHandler) GetNewsCate(ctx *server.Context) (interface{}, error) {
	var (
		lang  = "en"
		conds = []string{
			"status = 1",
			"deleted = 0",
		}
	)
	if ctx.Args.Has("lang") && ctx.Args.Get("lang") != "" {
		lang = ctx.Args.Get("lang")
	}
	langId, _ := cache.GetLang(lang)
	conds = append(conds, fmt.Sprintf("lang = %d", langId))
	var (
		querySQL = fmt.Sprintf("SELECT "+formatStruct.ParseStructFields(&model.NewsSource{}).ColsToString()+
			" FROM news_source "+
			"WHERE %v order by sort asc", strings.Join(conds, " AND "))
	)
	row, err := db.DB().Query(querySQL)
	if err != nil {
		log.Err(fmt.Sprintf("GetNewsCate %+v %+v", querySQL, err))
		return nil, errors.New(errorMsg.DataError)
	}
	defer row.Close()
	list := []*model.NewsSource{}
	for row.Next() {
		info := &model.NewsSource{}
		if err := row.Scan(formatStruct.ParseStructFields(info).GetPtrs()...); err != nil {
			log.Err(fmt.Sprintf("%v  %+v", querySQL, err))
			continue
		}
		list = append(list, info)
	}
	return map[string]interface{}{
		"list": list,
	}, nil
}
