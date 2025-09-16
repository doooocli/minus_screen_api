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
    MiniProgramCachePrefix      = "miniProgramList"
    MiniProgramExpired          = 1800 //半小时
    ProgramsTemplateCachePrefix = "miniProgramTemplateCache"
)

func SetMiniProgramCache(list []model.MiniProgram) error {
    if len(list) > 0 {
        data, _ := json.Marshal(list)

        if err := db.SysRedis().String(MiniProgramCachePrefix).Set(string(data)).Error(); err != nil {
            return err
        }
        return db.SysRedis().Key(MiniProgramCachePrefix).Expire(MiniProgramExpired).Error()
    }
    return nil
}

func GetMiniProgramListCache() ([]model.MiniProgram, error) {

    list := []model.MiniProgram{}

    result, err := db.SysRedis().String(MiniProgramCachePrefix).Get().String()
    if err != nil {
        return nil, err
    }

    err = json.Unmarshal([]byte(result), &list)

    return list, err
}

// 获取小程序模板缓存
func GetMiniProgramsTemplateCache(key string) []*model.MiniProgramTData {
    var list []*model.MiniProgramTData
    k := ProgramsTemplateCachePrefix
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

// 写入小程序模板缓存
func SetMiniProgramsTemplateCache(key string, list []*model.MiniProgramTData) {
    k := ProgramsTemplateCachePrefix
    _Json, err := libcom.JsonEncode(list)
    err = db.SysRedis().Hash(k).HSet(key, _Json).Error()
    db.SysRedis().Key(k).Expire(1800).Error()
    if err != nil {
        log.Err(fmt.Sprintf("SetMiniProgramsTemplateCache 小程序模板缓存数据失败 %v", err))
    }
}
