package cache

import (
	"go.manyji.com/lib/json"
	"minus_screen_api/internal/db"
	"minus_screen_api/internal/model"
)

const (
	StockListCachePrefix       = "stockListCache"
	PeriodStockInfoCachePrefix = "periodStockInfoCachePrefix" //某时段股票缓存
	StockListExpired           = 3600                         //1小时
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
	data, _ := json.Marshal(info)
	key := db.SysRedis().K(PeriodStockInfoCachePrefix, stock, period)
	if err := db.SysRedis().String(key).Set(string(data)).Error(); err != nil {
		return err
	}
	return db.SysRedis().Key(key).Expire(StockListExpired).Error()
}

func GetPeriodStockInfoCache(stock, period string) (*model.PeriodStockInfoResp, error) {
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
