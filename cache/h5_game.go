package cache

import (
	"fmt"
	"go.manyji.com/lib/json"
	"go.manyji.com/lib/log"
	"minus_screen_api/internal/db"
	"minus_screen_api/internal/model"
	libcom "minus_screen_api/internal/server/com"
)

const (
	H5GamesCachePrefix        = "h5GamesCache"
	H5GamesExpired            = 1800                      //半小时
	H5GameTemplateCachePrefix = "h5GameTemplateCacheData" //H5游戏模板缓存
)

func SetH5GamesListCache(list []model.H5Game) error {
	if len(list) > 0 {
		data, _ := json.Marshal(list)

		if err := db.SysRedis().String(H5GamesCachePrefix).Set(string(data)).Error(); err != nil {
			return err
		}
		return db.SysRedis().Key(H5GamesCachePrefix).Expire(H5GamesExpired).Error()
	}
	return nil
}

func GetH5GamesListCache() ([]model.H5Game, error) {

	list := []model.H5Game{}

	result, err := db.SysRedis().String(H5GamesCachePrefix).Get().String()
	if err != nil {
		return nil, err
	}

	err = json.Unmarshal([]byte(result), &list)

	return list, err
}

// 获取H5游戏缓存
func GetH5GameListCache(key string) []*model.GameTData {
	var list []*model.GameTData
	k := H5GameTemplateCachePrefix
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

// 写入H5游戏缓存
func SetH5GameListCache(key string, list []*model.GameTData) {
	k := H5GameTemplateCachePrefix
	_Json, err := libcom.JsonEncode(list)
	err = db.SysRedis().Hash(k).HSet(key, _Json).Error()
	db.SysRedis().Key(k).Expire(1800).Error()
	if err != nil {
		log.Err(fmt.Sprintf("SetViewpagerListCache 缓存数据失败 %v", err))
	}
}
