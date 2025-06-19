package handler

import (
	"errors"
	"fmt"
	"go.manyji.com/lib/config"
	"go.manyji.com/lib/formatStruct"
	"go.manyji.com/lib/log"
	"go.manyji.com/lib/redis"
	"minus_screen_api/cache"
	"minus_screen_api/internal/db"
	"minus_screen_api/internal/model"
	"minus_screen_api/internal/server"
)

var (
	assetsDomain = *config.String("assets.host", "https://www.adcsnx.com/policy/", "host")
)

type MiniProgramHandler struct {
}

// 推荐小程序列表
func (h *MiniProgramHandler) GetRecommendPrograms(ctx *server.Context) (interface{}, error) {

	listCache, err := cache.GetMiniProgramListCache()
	if err != nil && !errors.Is(err, redis.ErrNil) {
		log.Err("GetMiniProgramListCacheErr", err.Error())
	}

	if len(listCache) > 0 {
		return listCache, nil
	}

	querySql := "select " + formatStruct.ParseStructFields(&model.MiniProgram{}).ColsToString() +
		" from `mini_program_list` where status=1 and recommend=1 order by `weight` desc limit ?"
	rows, err := db.DB().Query(querySql, recommendNum)
	if err != nil {
		log.Err(fmt.Sprintf("%v %+v", querySql, err))
		return []model.MiniProgram{}, nil
	}
	defer rows.Close()

	list := []model.MiniProgram{}
	for rows.Next() {
		item := model.MiniProgram{}
		if err = rows.Scan(formatStruct.ParseStructFields(&item).GetPtrs()...); err != nil {
			log.Err(fmt.Sprintf("%v %+v", querySql, err))
			break
		}
		item.Download = fmt.Sprintf("%v%v", assetsDomain, item.Download)
		item.Icon = fmt.Sprintf("%v%v", assetsDomain, item.Icon)
		list = append(list, item)
	}

	if len(list) > 0 {
		if err = cache.SetMiniProgramCache(list); err != nil {
			log.Err("SetMiniProgramCacheErr", err.Error())
		}
	}

	return list, nil
}
