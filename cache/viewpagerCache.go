package cache

import (
	"fmt"
	"go.manyji.com/lib/log"
	"minus_screen_api/internal/db"
	"minus_screen_api/internal/model"
	libcom "minus_screen_api/internal/server/com"
)

var (
	ViewpagerTemplateCachePrefix = "viewpagerTemplateCacheData" // 轮播图模板缓存
)

// 获取轮播图缓存
func GetViewpagerListCache(key string) []*model.ViewpagerTData {
	var list []*model.ViewpagerTData
	k := ViewpagerTemplateCachePrefix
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

// 写入轮播图缓存
func SetViewpagerListCache(key string, list []*model.ViewpagerTData) {
	k := ViewpagerTemplateCachePrefix
	_Json, err := libcom.JsonEncode(list)
	err = db.SysRedis().Hash(k).HSet(key, _Json).Error()
	db.SysRedis().Key(k).Expire(1800).Error()
	if err != nil {
		log.Err(fmt.Sprintf("SetViewpagerListCache 缓存数据失败 %v", err))
	}
}
