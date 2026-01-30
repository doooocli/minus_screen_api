package cache

import (
	"minus_screen_api/internal/db"
)

const (
	ChannelAdUnitsHashKey = "channelAdUnits" // 渠道广告位缓存前缀
)

// GetChannelAdUnitsCache 获取缓存
func GetChannelAdUnitsCache(channel string) ([]byte, error) {
	return db.SysRedis().Hash(ChannelAdUnitsHashKey).HGet(channel).Bytes()
}
