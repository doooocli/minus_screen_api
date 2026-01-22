package cache

import (
    "fmt"
    "go.manyji.com/lib/json"
    "go.manyji.com/lib/log"
    "minus_screen_api/internal/db"
    "minus_screen_api/internal/model"
    libcom "minus_screen_api/internal/server/com"
    "minus_screen_api/pkg/yfinance"
    "time"
)

const (
    StockListCachePrefix       = "stockListCache"
    PeriodStockInfoCachePrefix = "periodStockInfoCachePrefix" //某时段股票缓存
    LiveStockInfoCachePrefix   = "liveStockInfoCachePrefix"   //股票分时数据
    StockListExpired           = 86400                        //1天
    RealtimeStockExpired       = 900                          //15分钟
    StockTemplateCachePrefix   = "StockTemplateCache"         //推荐股票列表缓存
    StockStatusCachePrefix     = "stockStatusCache"
    SearchStockCachePrefix     = "searchStockCache" // 搜索股票缓存

    // 股票搜索
    StockSearchCachePrefix = "stockSearch"
    StockSearchExpired     = 3600
)

func SetRecommendTickersCache(list []model.RecommendSymbol) error {
    if len(list) > 0 {
        data, _ := json.Marshal(list)

        if err := db.SysRedis().String(StockListCachePrefix).Set(string(data)).Error(); err != nil {
            return err
        }
        return db.SysRedis().Key(StockListCachePrefix).Expire(StockListExpired).Error()
    }
    return nil
}

func GetRecommendTickersCache() ([]model.RecommendSymbol, error) {
    list := []model.RecommendSymbol{}

    result, err := db.SysRedis().String(StockListCachePrefix).Get().String()
    if err != nil {
        return nil, err
    }

    err = json.Unmarshal([]byte(result), &list)

    return list, err
}

func SetPeriodStockInfoCache(stock, period string, info *model.PeriodStockInfoResp) error {
    if period == yfinance.RangeOneDay {
        return SetRealtimeStockInfoCache(stock, info)
    }

    data, _ := json.Marshal(info)
    key := db.SysRedis().K(PeriodStockInfoCachePrefix, stock, period)
    if err := db.SysRedis().String(key).Set(string(data)).Error(); err != nil {
        return err
    }

    now := time.Now()
    expire := time.Date(now.Year(), now.Month(), now.Day()+1, 0, 0, 0, 0, time.Local).Unix()
    return db.SysRedis().Key(key).Expire(int(expire - now.Unix())).Error()
}

func GetPeriodStockInfoCache(stock, period string) (*model.PeriodStockInfoResp, error) {
    if period == yfinance.RangeOneDay {
        item, err := GetRealtimeStockInfoCache(stock)
        if err != nil {
            return nil, err
        }
        return item[stock], nil
    }

    key := db.SysRedis().K(PeriodStockInfoCachePrefix, stock, period)
    info, err := db.SysRedis().String(key).Get().String()
    if err != nil {
        return nil, err
    }
    data := &model.PeriodStockInfoResp{}
    if err = json.Unmarshal([]byte(info), data); err != nil {
        return nil, err
    }

    return data, nil
}

// 实时数据
func SetRealtimeStockInfoCache(stock string, info *model.PeriodStockInfoResp) error {
    data, _ := json.Marshal(info)
    key := db.SysRedis().K(LiveStockInfoCachePrefix, yfinance.RangeOneDay)
    err := db.SysRedis().Hash(key).HSet(stock, string(data)).Error()
    if err != nil {
        return err
    }
    return db.SysRedis().Key(key).Expire(RealtimeStockExpired).Error()
}

func BatchSetRealtimeStockInfoCache(data ...*model.PeriodStockInfoResp) error {
    key := db.SysRedis().K(LiveStockInfoCachePrefix, yfinance.RangeOneDay)
    list := make(map[string]any)
    for _, v := range data {
        item, _ := json.Marshal(v)
        list[v.Meta.Symbol] = string(item)
    }

    return db.SysRedis().Hash(key).HMSet(list).Error()
}

func GetRealtimeStockInfoCache(stock ...string) (map[string]*model.PeriodStockInfoResp, error) {
    key := db.SysRedis().K(LiveStockInfoCachePrefix, yfinance.RangeOneDay)
    list, err := db.SysRedis().Hash(key).HMGet(stock...).Strings()
    if err != nil {
        return nil, err
    }

    var resp = make(map[string]*model.PeriodStockInfoResp)
    for _, v := range list {
        data := &model.PeriodStockInfoResp{}
        if err = json.Unmarshal([]byte(v), data); err != nil {
            log.Err(err.Error(), v)
            continue
        }
        resp[data.Meta.Symbol] = data
    }
    return resp, nil
}

// 股票代码列表
func GetRealtimeStockKeys() ([]string, error) {
    key := db.SysRedis().K(LiveStockInfoCachePrefix, yfinance.RangeOneDay)
    return db.SysRedis().Hash(key).HKeys().Strings()
}

func SetSearchCache(keyword string, list []*model.PeriodStockInfoResp) error {
    if len(list) > 0 {
        key := db.SysRedis().K(StockSearchCachePrefix, keyword)
        data, _ := json.Marshal(list)

        if err := db.SysRedis().String(key).Set(string(data)).Error(); err != nil {
            return err
        }
        return db.SysRedis().Key(key).Expire(StockSearchExpired).Error()
    }
    return nil
}

func GetSearchCache(keyword string) ([]*model.PeriodStockInfoResp, error) {
    key := db.SysRedis().K(StockSearchCachePrefix, keyword)

    list := []*model.PeriodStockInfoResp{}

    result, err := db.SysRedis().String(key).Get().String()
    if err != nil {
        return nil, err
    }

    err = json.Unmarshal([]byte(result), &list)

    return list, err
}

/******* 新接口缓存 *******/
// 获取推荐股票缓存
func GetRecommendStockListCache(key string) []*model.RecommendStockTData {
    list := []*model.RecommendStockTData{}
    k := StockTemplateCachePrefix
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

// 写入推荐股票缓存
func SetRecommendStockListCache(key string, list []*model.RecommendStockTData) {
    k := StockTemplateCachePrefix
    _Json, err := libcom.JsonEncode(list)
    err = db.SysRedis().Hash(k).HSet(key, _Json).Error()
    db.SysRedis().Key(k).Expire(1800).Error()
    if err != nil {
        log.Err(fmt.Sprintf("SetRecommendStockListCache 缓存数据失败 %v", err))
    }
}

// 获取股票状态缓存
func GetStockStatusCache(key string) (int, error) {
    k := fmt.Sprintf("%s:%s", StockStatusCachePrefix, key)
    status, err := db.SysRedis().String(k).Get().Int()
    return status, err
}

// 写入股票状态缓存
func SetStockStatusCache(key string, status int) {
    k := fmt.Sprintf("%s:%s", StockStatusCachePrefix, key)
    err := db.SysRedis().String(k).Set(status).Error()
    if err != nil {
        log.Err(fmt.Sprintf("SetStockStatusCache 缓存数据失败 %v", err))
    }
    _ = db.SysRedis().Key(k).Expire(604800).Error()
}

// 获取搜索股票缓存
func GetSearchStockCache(key string) *model.SearchStockListResp {
    var info *model.SearchStockListResp
    k := SearchStockCachePrefix
    isset, _ := db.SysRedis().Hash(k).HExists(key).Bool()
    if isset {
        cacheData, _ := db.SysRedis().Hash(k).HGet(key).String()
        err := libcom.JsonDecode(cacheData, &info)
        if err != nil {
            log.Err(fmt.Sprintf("%v ", err))
        }

    }
    return info
}

// 写入搜索股票缓存
func SetSearchStockCache(key string, info *model.SearchStockListResp) {
    k := SearchStockCachePrefix
    _Json, err := libcom.JsonEncode(info)
    err = db.SysRedis().Hash(k).HSet(key, _Json).Error()
    db.SysRedis().Key(k).Expire(1800).Error()
    if err != nil {
        log.Err(fmt.Sprintf("SetSearchStockCache 缓存数据失败 %v", err))
    }
}
