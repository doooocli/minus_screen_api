package handler

import (
	"errors"
	"fmt"
	"go.manyji.com/lib/formatStruct"
	"go.manyji.com/lib/log"
	"go.manyji.com/lib/redis"
	"go.manyji.com/lib/util/convert"
	"math/rand"
	"minus_screen_api/internal/db"
	"minus_screen_api/internal/model"
	"minus_screen_api/internal/server"
	libcom "minus_screen_api/internal/server/com"
	"minus_screen_api/pkg/errorMsg"
	"strings"
	"time"
)

type NewsHandler struct {
}

var (
	NewsViewCacheDataPrefix       = "newsViewCacheData"
	NewsChoiceDataCacheDataPrefix = "newsChoiceDataCacheData"
)

// 获取精选资讯
func (h *NewsHandler) GetChoiceNews(ctx *server.Context) (interface{}, error) {
	var (
		num      = 5
		cacheNum = 30
		conds    = []string{
			"status = 2",
			"deleted = 0",
		}
	)
	if ctx.Args.Has("num") && ctx.Args.Get("num") != "" {
		num = convert.Atoi(ctx.Args.Get("num"))
	}
	isset, err := db.SysRedis().Key(NewsChoiceDataCacheDataPrefix).Exists().Bool()
	if err != nil {
		log.Err(fmt.Sprintf("%v ", err))
		return nil, err
	}
	list := []*model.NewsData{}
	if isset {
		cacheData, err := db.SysRedis().String(NewsChoiceDataCacheDataPrefix).Get().String()
		err = libcom.JsonDecode(cacheData, &list)
		if err != nil {
			log.Err(fmt.Sprintf("%v ", err))
			return nil, err
		}
	} else {
		var (
			querySQL = fmt.Sprintf("SELECT "+formatStruct.ParseStructFields(&model.NewsData{}, "content", "views").ColsToString()+
				" FROM news "+
				"WHERE %v  ORDER BY published DESC LIMIT ? ", strings.Join(conds, " AND "))
		)
		log.Info(fmt.Sprintf("获取精选资讯列表:%v 条", cacheNum))
		row, err := db.DB().Query(querySQL, cacheNum)
		if err != nil {
			log.Err(fmt.Sprintf("GetChoiceNews %+v %+v", querySQL, err))
			return nil, err
		}
		defer row.Close()
		for row.Next() {
			info := &model.NewsData{}
			if err := row.Scan(formatStruct.ParseStructFields(info, "content", "views").GetPtrs()...); err != nil {
				log.Err(fmt.Sprintf("%+v %+v %+v", querySQL, ctx.DeviceId, err))
				continue
			}
			list = append(list, info)
		}
		if len(list) == 0 {
			return map[string]interface{}{
				"list": list,
			}, nil
		}
		_Json, err := libcom.JsonEncode(list)
		err = db.SysRedis().String(NewsChoiceDataCacheDataPrefix).Set(_Json).Error()
		db.SysRedis().Key(NewsChoiceDataCacheDataPrefix).Expire(1800).Error()
		if err != nil {
			log.Err(fmt.Sprintf("GetChoiceNews 缓存数据失败 %v", err))
		}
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
		item.Views, _ = db.SysRedis().Zset(NewsViewCacheDataPrefix).ZScore(item.Id).Int64()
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
	count := 0
	db.DB().QueryRow(fmt.Sprintf("SELECT COUNT(*) as count FROM `news` WHERE %v", strings.Join(conds, " AND "))).Scan(&count)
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
	return map[string]interface{}{
		"info": info,
	}, nil
}
