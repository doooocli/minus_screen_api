package cache

import (
	"fmt"
	"go.manyji.com/lib/config"
	"go.manyji.com/lib/formatStruct"
	"go.manyji.com/lib/log"
	"go.manyji.com/lib/redis"
	"minus_screen_api/internal/db"
	"minus_screen_api/internal/model"
	libcom "minus_screen_api/internal/server/com"
	"strconv"
	"strings"
)

var (
	NewsViewCacheDataPrefix       = "newsViewCacheData"
	NewsChoiceDataCacheDataPrefix = "newsChoiceDataCacheData"
	newsDomain                    = *config.String("news.domain", "http://192.168.1.30:10920", "新闻详情页")
)

// 获取缓存数据
func GetChoiceNewsCache(module int) ([]*model.NewsData, error) {
	var (
		cacheNum = 50
		conds    = []string{
			"n.status = 2",
			"n.deleted = 0",
			"nm.module_id = " + strconv.Itoa(module),
		}
	)
	list := []*model.NewsData{}
	k := NewsChoiceDataCacheDataPrefix
	isset, _ := db.SysRedis().Hash(k).HExists(strconv.Itoa(module)).Bool()
	if isset {
		cacheData, _ := db.SysRedis().Hash(k).HGet(strconv.Itoa(module)).String()
		err := libcom.JsonDecode(cacheData, &list)
		if err != nil {
			log.Err(fmt.Sprintf("%v ", err))
		}
		return list, err
	}
	var (
		querySQL = fmt.Sprintf("SELECT "+formatStruct.ParseStructFields(&model.NewsData{}, "n.content").ColsToString()+
			" FROM news  as n INNER JOIN news_source as s ON n.source_id = s.id AND s.status = 1 "+
			"INNER JOIN news_module as nm ON n.id = nm.news_id "+
			"WHERE %v  GROUP BY n.id ORDER BY published DESC LIMIT ? ", strings.Join(conds, " AND "))
	)
	row, err := db.DB().Query(querySQL, cacheNum)
	if err != nil {
		log.Err(fmt.Sprintf("GetChoiceNews %+v %+v", querySQL, err))
		return list, err
	}
	defer row.Close()
	desLen := 300
	for row.Next() {
		info := &model.NewsData{}
		if err := row.Scan(formatStruct.ParseStructFields(info, "n.content").GetPtrs()...); err != nil {
			log.Err(fmt.Sprintf("%+v %+v", querySQL, err))
			continue
		}
		info.Link = fmt.Sprintf("%s%s%d", newsDomain, "/detail?id=", info.Id)
		// 截取简介
		runes := []rune(info.Description)
		info.Description = string(runes)
		if len(runes) > desLen {
			info.Description = string(runes[:desLen])
		}
		list = append(list, info)
	}
	if len(list) == 0 {
		return list, nil
	}
	_Json, err := libcom.JsonEncode(list)
	err = db.SysRedis().Hash(k).HSet(strconv.Itoa(module), _Json).Error()
	db.SysRedis().Key(k).Expire(1800).Error()
	if err != nil {
		log.Err(fmt.Sprintf("GetChoiceNews 缓存数据失败 %v", err))
	}
	return list, nil
}

// 获取查看次数缓存
func GetNewsViewsCache(id int64) (int64, error) {
	return db.SysRedis().Zset(NewsViewCacheDataPrefix).ZScore(id).Int64()
}

// 保存查看次数缓存
func SaveNewsViewCache(id int64) error {
	item := &redis.ZData{
		Score:  1,
		Member: id,
	}
	return db.SysRedis().Zset(NewsViewCacheDataPrefix).ZIncrBy(item).Error()
}
