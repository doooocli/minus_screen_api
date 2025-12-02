package cache

import (
	"encoding/json"
	"fmt"
	"go.manyji.com/lib/log"
	"go.manyji.com/lib/request/com"
	"minus_screen_api/internal/db"
	"minus_screen_api/internal/model"
	libcom "minus_screen_api/internal/server/com"
)

var (
	AppVersionInfoCachePrefix = "appVersionInfoCacheData" // app版本缓存
	AppPatchPkgCachePrefix    = "appPatchPkgCacheData"    // app补丁缓存
	AppPatchTaskCachePrefix   = "appPatchTaskCacheData"   // 补丁任务缓存
)

type PatchTaskFilter string

var PatchTaskFilterDevId PatchTaskFilter = "devId"
var PatchTaskFilterDevModel PatchTaskFilter = "devModel"
var PatchTaskFilterCountryRegion PatchTaskFilter = "countryRegion"

func AppPatchTaskFilterInfoCache(filed PatchTaskFilter, channelId, version, value string) bool {
	k := fmt.Sprintf("%s/%s/%s/%s", AppPatchTaskCachePrefix, filed, channelId, version)
	count, err := db.SysRedis().Set(k).SCard().Int()
	if err != nil {
		log.Err(fmt.Sprintf("AppPatchTaskFilterInfoCache SCard %s %+v", k, err))
		return false
	}
	if count == 0 {
		return true
	}

	ok, err := db.SysRedis().Set(k).SIsMember(value).Bool()
	if err != nil {
		log.Err(fmt.Sprintf("AppPatchTaskFilterInfoCache SIsMember %s %+v", k, err))
		return false
	}
	return ok
}

// 获取app补丁任务缓存
func GetAppPatchTaskInfoCache(channelId, version string) *model.AppPatchTask {
	var task *model.AppPatchTask
	k := fmt.Sprintf("%s/%s/%s", AppPatchTaskCachePrefix, channelId, version)
	exist, _ := db.SysRedis().Key(k).Exists().Bool()
	if !exist {
		return task
	}
	jsonStr, err := db.SysRedis().String(k).Get().String()
	if err != nil {
		log.Err("GetAppPatchTaskInfoCache HGetAll err :"+k, err)
		return task
	}
	err = com.JsonDecode(jsonStr, &task)
	if err != nil {
		log.Err("GetAppPatchTaskInfoCache mapToStruct err :"+k, jsonStr, err)
	}
	return task
}

// 获取app补丁缓存
func GetAppPatchPkgInfoCache(id int64) *model.AppPatchPkg {
	var pkg *model.AppPatchPkg
	k := fmt.Sprintf("%s/%d", AppPatchPkgCachePrefix, id)
	exist, _ := db.SysRedis().Key(k).Exists().Bool()
	if !exist {
		return pkg
	}
	jsonStr, err := db.SysRedis().String(k).Get().String()
	if err != nil {
		log.Err("GetAppPatchPkgInfoCache HGetAll err :" + k)
		return pkg
	}
	err = com.JsonDecode(jsonStr, &pkg)
	if err != nil {
		log.Err("GetAppPatchPkgInfoCache mapToStruct err :"+k, jsonStr)
	}
	return pkg
}

// 写入app补丁缓存
func SetAppPatchPkgInfoCache(pkg *model.AppPatchPkg) {
	k := fmt.Sprintf("%s/%d", AppPatchPkgCachePrefix, pkg.Id)
	data, _ := com.JsonEncode(pkg)
	err := db.SysRedis().String(k).Set(data).Error()
	if err != nil {
		log.Err(fmt.Sprintf("SetAppPatchPkgInfoCache 写入app补缓存数据失败 %v | %+v", err, pkg))
		return
	}
}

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

func mapToStruct(m map[string]string, out interface{}) error {
	b, err := json.Marshal(m)
	if err != nil {
		return err
	}
	return json.Unmarshal(b, out)
}
