package cache

import (
	"go.manyji.com/lib/json"
	"go.manyji.com/lib/log"
	"minus_screen_api/internal/db"
	"minus_screen_api/internal/model"
	"minus_screen_api/pkg/yfinance"
	"time"
)

const (
	StockListCachePrefix       = "stockListCache"
	PeriodStockInfoCachePrefix = "periodStockInfoCachePrefix" //某时段股票缓存
	LiveStockInfoCachePrefix   = "liveStockInfoCachePrefix"   //股票分时数据
	StockListExpired           = 86400                        //1天
	RealtimeStockExpired       = 300                          //5分钟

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
	return db.SysRedis().Hash(key).HSet(stock, string(data)).Error()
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
	for index, v := range list {
		data := &model.PeriodStockInfoResp{}
		if err = json.Unmarshal([]byte(v), data); err != nil {
			log.Err(err.Error(), v)
			data.Meta = &model.StockMeta{
				Symbol: stock[index],
			}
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
