package cache

import (
	"errors"
	"fmt"
	"go.manyji.com/lib/redis"
	"minus_screen_api/internal/db"
)

const debounceKey = "debounce"

func FormSubmitDebounce(flag, ip string) (bool, error) {
	k := fmt.Sprintf("%s/%s/%s", debounceKey, flag, ip)
	exists, err := db.SysRedis().Key(k).Exists().Bool()
	if err != nil {
		return false, err
	}
	if exists {
		return false, errors.New("too frequent (debounce)")
	}
	err = db.SysRedis().String(k).Set(redis.SetValue("1").Ex(60)).Error()
	if err != nil {
		return false, err
	}
	return true, nil
}
