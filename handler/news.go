package handler

import (
	"errors"
	"fmt"
	"go.manyji.com/lib/formatStruct"
	"go.manyji.com/lib/log"
	"go.manyji.com/lib/redis"
	"go.manyji.com/lib/util/convert"
	"minus_screen_api/internal/db"
	"minus_screen_api/internal/model"
	"minus_screen_api/internal/server"
	"minus_screen_api/pkg/errorMsg"
	"strings"
)

type NewsHandler struct {
}

var (
	NewsViewCacheDataPrefix = "newsViewCacheData"
)

// 获取资讯列表
func (h *NewsHandler) GetNews(ctx *server.Context) (interface{}, error) {
	var (
		pageIndex = 1
		pageSize  = 30
		conds     = []string{
			"status = 2",
			"deleted = 0",
		}
	)
	if ctx.Args.Has("page_index") && ctx.Args.Get("page_index") != "" {
		pageIndex = convert.Atoi(ctx.Args.Get("page_index"))
	}
	if ctx.Args.Has("page_size") && ctx.Args.Get("page_size") != "" {
		pageSize = convert.Atoi(ctx.Args.Get("page_size"))
	}
	var (
		querySQL = fmt.Sprintf("SELECT "+formatStruct.ParseStructFields(&model.NewsData{}, "content", "views").ColsToString()+
			" FROM news "+
			"WHERE %v  ORDER BY published DESC LIMIT ? OFFSET ?", strings.Join(conds, " AND "))
	)
	log.Info(fmt.Sprintf("获取新闻列表:%v  page_size:%v page_index:%v", querySQL, pageSize, (pageIndex-1)*pageSize))
	row, err := db.DB().Query(querySQL, pageSize, (pageIndex-1)*pageSize)
	if err != nil {
		log.Err(fmt.Sprintf("GetNews %+v %+v", querySQL, err))
		return nil, err
	}
	defer row.Close()
	list := []*model.NewsData{}
	for row.Next() {
		info := &model.NewsData{}
		if err := row.Scan(formatStruct.ParseStructFields(info, "content", "views").GetPtrs()...); err != nil {
			log.Err(fmt.Sprintf("%+v %+v %+v", querySQL, ctx.DeviceId, err))
			continue
		}
		info.Views, _ = db.SysRedis().Zset(NewsViewCacheDataPrefix).ZScore(info.Id).Int64()
		list = append(list, info)
	}
	return list, nil
}

// 获取资讯详情
func (h *NewsHandler) GetNewsInfo(ctx *server.Context) (interface{}, error) {
	if !ctx.Args.Has("id") || ctx.Args.Get("id") == "" {

		return nil, errors.New(errorMsg.ParamError)
	}
	info := &model.NewsData{}
	querySql := "SELECT " + formatStruct.ParseStructFields(&model.NewsData{}, "views").ColsToString() + " FROM `news` WHERE id = ?"
	row := db.DB().QueryRow(querySql, ctx.Args.Get("id"))
	err := row.Scan(formatStruct.ParseStructFields(info, "views").GetPtrs()...)
	if err != nil {
		log.Err(fmt.Sprintf("GetNewsInfo %+v  %+v", querySql, ctx.Args.Get("id"), err))
	}
	//访问量加1
	item := &redis.ZData{
		Score:  1,
		Member: ctx.Args.Get("id"),
	}
	err = db.SysRedis().Zset(NewsViewCacheDataPrefix).ZIncrBy(item).Error()
	if err != nil {
		log.Err(fmt.Sprintf("NewsViewCacheData  %+v  ", ctx.Args.Get("id"), err))
	}
	info.Views, _ = db.SysRedis().Zset(NewsViewCacheDataPrefix).ZScore(ctx.Args.Get("id")).Int64()
	return info, nil
}
