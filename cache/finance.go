package cache

import (
	"go.manyji.com/lib/json"
	"minus_screen_api/internal/db"
	"minus_screen_api/internal/model"
)

const (
	StockListCachePrefix = "stockListCache"
	StockListExpired     = 1800 //半小时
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
