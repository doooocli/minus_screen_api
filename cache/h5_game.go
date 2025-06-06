package cache

import (
	"go.manyji.com/lib/json"
	"minus_screen_api/internal/db"
	"minus_screen_api/internal/model"
)

const (
	H5GamesCachePrefix = "h5GamesCache"
	H5GamesExpired     = 1800 //半小时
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
