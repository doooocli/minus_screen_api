package cache

import (
	"go.manyji.com/lib/json"
	"minus_screen_api/internal/db"
	"minus_screen_api/internal/model"
)

const (
	MiniProgramCachePrefix = "miniProgramList"
	MiniProgramExpired     = 1800 //半小时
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
