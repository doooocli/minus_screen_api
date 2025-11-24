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
    ModuleConfigCachePrefix       = "moduleConfigCache"
    ModuleLanguageCachePrefix     = "moduleLanguageCache"
    ModuleConfigOptionCachePrefix = "moduleConfigOptionCache"
    ModuleConfigInfoCachePrefix   = "moduleConfigInfoCache"     // 模块信息缓存
    ModuleConfigExpired           = 3600                        //1小时
    ModuleTemplateCachePrefix     = "moduleTemplateCacheData"   // 模块模板缓存
    DiscoverTemplateCachePrefix   = "discoverTemplateCacheData" // 发现模块模板缓存
    TagContentListCachePrefix     = "tagContentListCacheData"   // 标签内容列表缓存
    ModuleSearchCachePrefix       = "moduleSearchCacheData"     // 模块搜索地址缓存
)

func SetModuleConfigListCacheOld(list []model.ModuleConfig) error {
    if len(list) > 0 {
        data, _ := json.Marshal(list)

        if err := db.SysRedis().String(ModuleConfigCachePrefix).Set(string(data)).Error(); err != nil {
            return err
        }
        return db.SysRedis().Key(ModuleConfigCachePrefix).Expire(ModuleConfigExpired).Error()
    }
    return nil
}

func GetModuleConfigListCacheOld() ([]model.ModuleConfig, error) {

    list := []model.ModuleConfig{}

    result, err := db.SysRedis().String(ModuleConfigCachePrefix).Get().String()
    if err != nil {
        return nil, err
    }

    err = json.Unmarshal([]byte(result), &list)

    return list, err
}

func SetModuleLanguageCache(list []model.ModuleLanguage) error {
    if len(list) > 0 {
        data, _ := json.Marshal(list)

        if err := db.SysRedis().String(ModuleLanguageCachePrefix).Set(string(data)).Error(); err != nil {
            return err
        }
        return db.SysRedis().Key(ModuleLanguageCachePrefix).Expire(ModuleConfigExpired).Error()
    }
    return nil
}

func GetModuleLanguageCache() (map[int64]map[int64]string, error) {

    list := []model.ModuleLanguage{}

    result, err := db.SysRedis().String(ModuleLanguageCachePrefix).Get().String()
    if err != nil {
        return nil, err
    }

    if err = json.Unmarshal([]byte(result), &list); err != nil {
        return nil, err
    }

    resp := make(map[int64]map[int64]string)

    for _, v := range list {
        if itemList, ok := resp[v.LangId]; ok {
            itemList[v.ModuleId] = v.Translate
        } else {
            resp[v.LangId] = map[int64]string{
                v.ModuleId: v.Translate,
            }
        }
    }

    return resp, nil
}

func SetModuleConfigOptionCache(option string) error {
    if err := db.SysRedis().String(ModuleConfigOptionCachePrefix).Set(option).Error(); err != nil {
        return err
    }
    return db.SysRedis().Key(ModuleConfigOptionCachePrefix).Expire(ModuleConfigExpired).Error()
}

func GetModuleConfigOptionCache() (string, error) {
    return db.SysRedis().String(ModuleConfigOptionCachePrefix).Get().String()
}

// 获取模块信息缓存
func GetModuleConfigInfoCache(key string) model.ModuleConfigInfo {
    var info model.ModuleConfigInfo
    k := ModuleConfigInfoCachePrefix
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

// 写入模块信息缓存
func SetModuleConfigInfoCache(key string, info model.ModuleConfigInfo) {
    k := ModuleConfigInfoCachePrefix
    _Json, err := libcom.JsonEncode(info)
    err = db.SysRedis().Hash(k).HSet(key, _Json).Error()
    db.SysRedis().Key(k).Expire(1800).Error()
    if err != nil {
        log.Err(fmt.Sprintf("SetModuleConfigInfoCache 缓存数据失败 %v", err))
    }
}

/****** 新版本接口缓存 ******/
// 获取模块列表缓存
func GetModuleConfigListCache(key string) []*model.ModuleConfigData {

    var list []*model.ModuleConfigData
    k := ModuleTemplateCachePrefix
    exist, _ := db.SysRedis().Hash(k).HExists(key).Bool()
    if exist {
        cacheData, _ := db.SysRedis().Hash(k).HGet(key).String()
        err := libcom.JsonDecode(cacheData, &list)
        if err != nil {
            log.Err(err)
        }

    }
    return list
}

// 写入模块列表缓存
func SetModuleConfigListCache(key string, list []*model.ModuleConfigData) {
    k := ModuleTemplateCachePrefix
    _Json, err := libcom.JsonEncode(list)
    err = db.SysRedis().Hash(k).HSet(key, _Json).Error()
    db.SysRedis().Key(k).Expire(1800).Error()
    if err != nil {
        log.Err(fmt.Sprintf("SetModuleConfigListCache 缓存数据失败 %v", err))
    }
}

// 获取发现模块列表缓存
func GetDiscoverListCache(key string) []*model.Discover {
    var list []*model.Discover
    k := DiscoverTemplateCachePrefix
    exist, _ := db.SysRedis().Hash(k).HExists(key).Bool()
    if exist {
        cacheData, _ := db.SysRedis().Hash(k).HGet(key).String()
        err := libcom.JsonDecode(cacheData, &list)
        if err != nil {
            log.Err(err)
        }

    }
    return list
}

// 写入发现模块列表缓存
func SetDiscoverListCache(key string, list []*model.Discover) {
    k := DiscoverTemplateCachePrefix
    _Json, err := libcom.JsonEncode(list)
    err = db.SysRedis().Hash(k).HSet(key, _Json).Error()
    db.SysRedis().Key(k).Expire(1800).Error()
    if err != nil {
        log.Err(fmt.Sprintf("SetDiscoverListCache 缓存数据失败 %v", err))
    }
}

// 标签内容列表
func GetTagContentListCache(key string) []*model.TagContentTranslate {
    var list []*model.TagContentTranslate
    k := TagContentListCachePrefix
    exist, _ := db.SysRedis().Hash(k).HExists(key).Bool()
    if exist {
        cacheData, _ := db.SysRedis().Hash(k).HGet(key).String()
        err := libcom.JsonDecode(cacheData, &list)
        if err != nil {
            log.Err(err)
        }

    }
    return list
}
func SetTagContentListCache(key string, list []*model.TagContentTranslate) {
    k := TagContentListCachePrefix
    _Json, err := libcom.JsonEncode(list)
    err = db.SysRedis().Hash(k).HSet(key, _Json).Error()
    _ = db.SysRedis().Key(k).Expire(1800).Error()
    if err != nil {
        log.Err(fmt.Sprintf("SetTagContentListCache 缓存数据失败 %v", err))
    }
}
func GetTagContentAllListCache() map[string][]*model.TagContentAllTranslate {
    var list map[string][]*model.TagContentAllTranslate
    k := TagContentListCachePrefix
    cacheData, _ := db.SysRedis().String(k).Get().String()
    if cacheData != "" {
        err := libcom.JsonDecode(cacheData, &list)
        if err != nil {
            log.Err(err)
        }
    }

    return list
}
func SetTagContentAllListCache(list map[string][]*model.TagContentAllTranslate) {
    k := TagContentListCachePrefix
    _Json, err := libcom.JsonEncode(list)
    err = db.SysRedis().String(k).Set(_Json).Error()
    err = db.SysRedis().Key(k).Expire(1800).Error()
    if err != nil {
        log.Err(fmt.Sprintf("SetTagContentAllListCache 缓存数据失败 %v", err))
    }
}

// 模块搜索地址缓存
func GetModuleSearchCache(key string) model.ModuleSearch {
    var info model.ModuleSearch
    k := ModuleSearchCachePrefix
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
func SetModuleSearchCache(key string, info model.ModuleSearch) {
    k := ModuleSearchCachePrefix
    _Json, err := libcom.JsonEncode(info)
    err = db.SysRedis().Hash(k).HSet(key, _Json).Error()
    db.SysRedis().Key(k).Expire(1800).Error()
    if err != nil {
        log.Err(fmt.Sprintf("SetModuleConfigInfoCache 缓存数据失败 %v", err))
    }
}
