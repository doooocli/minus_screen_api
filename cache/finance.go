package cache

import (
	"go.manyji.com/lib/json"
	"minus_screen_api/internal/db"
	"minus_screen_api/internal/model"
	"minus_screen_api/pkg/yfinance"
)

const (
	StockListCachePrefix       = "stockListCache"
	PeriodStockInfoCachePrefix = "periodStockInfoCachePrefix" //某时段股票缓存
	StockListExpired           = 86400                        //1天
	//RealtimeStockExpired       = 300                          //5分钟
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
	return db.SysRedis().Key(key).Expire(StockListExpired).Error()
}

func GetPeriodStockInfoCache(stock, period string) (*model.PeriodStockInfoResp, error) {
	if period == yfinance.RangeOneDay {
		return GetRealtimeStockInfoCache(stock)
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

// 实时数据  1分钟后过期
func SetRealtimeStockInfoCache(stock string, info *model.PeriodStockInfoResp) error {
	data, _ := json.Marshal(info)
	key := db.SysRedis().K(PeriodStockInfoCachePrefix, stock, yfinance.RangeOneDay)
	return db.SysRedis().String(key).Set(string(data)).Error()
	/*if err := db.SysRedis().String(key).Set(string(data)).Error(); err != nil {
		return err
	}*/
	//return db.SysRedis().Key(key).Expire(RealtimeStockExpired).Error()
}

func GetRealtimeStockInfoCache(stock string) (*model.PeriodStockInfoResp, error) {
	key := db.SysRedis().K(PeriodStockInfoCachePrefix, stock, yfinance.RangeOneDay)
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
