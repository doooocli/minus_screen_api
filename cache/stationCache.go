package cache

import (
	"fmt"
	"go.manyji.com/lib/log"
	"minus_screen_api/internal/db"
	"minus_screen_api/internal/model"
	libcom "minus_screen_api/internal/server/com"
)

var (
	StationTemplateCachePrefix = "stationTemplateCacheData" // 电台列表模板缓存
)

// 获取电台列表缓存
func GetStationListCache(key string) []*model.StationTData {
	var list []*model.StationTData
	k := StationTemplateCachePrefix
	isset, _ := db.SysRedis().Hash(k).HExists(key).Bool()
	if isset {
		cacheData, _ := db.SysRedis().Hash(k).HGet(key).String()
		err := libcom.JsonDecode(cacheData, &list)
		if err != nil {
			log.Err(fmt.Sprintf("%v ", err))
		}

	}
	return list
}

// 写入电台列表缓存
func SetStationListCache(key string, list []*model.StationTData) {
	k := StationTemplateCachePrefix
	_Json, err := libcom.JsonEncode(list)
	err = db.SysRedis().Hash(k).HSet(key, _Json).Error()
	db.SysRedis().Key(k).Expire(1800).Error()
	if err != nil {
		log.Err(fmt.Sprintf("SetStationListCache 缓存数据失败 %v", err))
	}
}
