package cache

import (
	"errors"
	"fmt"
	"go.manyji.com/lib/formatStruct"
	"go.manyji.com/lib/json"
	"go.manyji.com/lib/log"
	"go.manyji.com/lib/mysql"
	"minus_screen_api/internal/db"
	"minus_screen_api/internal/model"
	libcom "minus_screen_api/internal/server/com"
	"minus_screen_api/pkg/errorMsg"
)

var (
	GameHotListCacheDataPrefix        = "gameHotListCacheData"
	ApplicationHotListCacheDataPrefix = "applicationHotListCacheData"
	HotAppsTemplateCacheDataPrefix    = "hotAppsTemplateCacheData" // 热门应用模板缓存
)

// 获取app缓存数据
func SetAppsCache(app *model.AppInfo) error {
	res, err := json.Marshal(app)
	if err != nil {
		return err
	}
	return db.SysRedis().String(app.AppId).Set(res).Error()
}

func GetAppInfoCache(appId string) (*model.AppInfo, error) {
	retData := &model.AppInfo{AppId: ""}
	result, err := db.SysRedis().String(appId).Get().String()
	if err != nil {
		return retData, err
	}

	if result == "" {
		return retData, errors.New(errorMsg.RecordNotFound)
	}
	err = json.Unmarshal([]byte(result), retData)
	if err != nil {
		return retData, err
	}
	return retData, err
}

func SetAppCache(appKey string, app *model.AppInfo) error {
	data, _ := libcom.JsonEncode(app)
	return db.SysRedis().String(appKey).Set(data).Error()
}

// 保存应用信息
func SetAppInfoCache(apps ...*model.AppInfo) error {
	appDB := db.DB()
	if err := appDB.Transaction(func(tx *mysql.Tx) error {
		for _, v := range apps {
			parseData := formatStruct.ParseStructFields(v, "id")
			sql, values := parseData.FormatAddSqlNoArgs("apps_info")
			_, err := appDB.Exec(sql, values...)
			if err != nil {
				return err
			}
		}
		return nil
	}); err != nil {
		return err
	}
	return nil
}

/******* 新接口缓存 *******/
// 获取热门应用缓存
func GetHotAppsListCache(key string) []*model.HotAppInfoTData {
	var list []*model.HotAppInfoTData
	k := HotAppsTemplateCacheDataPrefix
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

// 写入获取热门应用缓存
func SetHotAppsListCache(key string, list []*model.HotAppInfoTData) {
	k := HotAppsTemplateCacheDataPrefix
	_Json, err := libcom.JsonEncode(list)
	err = db.SysRedis().Hash(k).HSet(key, _Json).Error()
	db.SysRedis().Key(k).Expire(1800).Error()
	if err != nil {
		log.Err(fmt.Sprintf("GetChoiceNews 缓存数据失败 %v", err))
	}
}
