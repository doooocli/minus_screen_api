package cache

import (
	"fmt"
	"go.manyji.com/lib/log"
	"minus_screen_api/internal/db"
	"minus_screen_api/internal/model"
	libcom "minus_screen_api/internal/server/com"
)

var (
	AppVersionInfoCachePrefix = "appVersionInfoCacheData" // app版本缓存
)

// 获取app版本缓存
func GetAppVersionInfoCache(key string) model.AppVersionInfo {
	var info model.AppVersionInfo
	k := AppVersionInfoCachePrefix
	exist, _ := db.SysRedis().Hash(k).HExists(key).Bool()
	if exist {
		cacheData, _ := db.SysRedis().Hash(k).HGet(key).String()
		err := libcom.JsonDecode(cacheData, &info)
		if err != nil {
			log.Err(err)
		}

	}
	return info
}

// 写入app版本缓存
func SetAppVersionInfoCache(key string, info model.AppVersionInfo) {
	k := AppVersionInfoCachePrefix
	_Json, err := libcom.JsonEncode(info)
	err = db.SysRedis().Hash(k).HSet(key, _Json).Error()
	db.SysRedis().Key(k).Expire(1800).Error()
	if err != nil {
		log.Err(fmt.Sprintf("SetAppVersionInfoCache 缓存数据失败 %v", err))
	}
}
