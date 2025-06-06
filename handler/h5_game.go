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
	recommendNum = *config.Int("games.recommend", 8, "游戏推荐数量")
	gameDomain   = *config.String("games.domain", "http://192.168.1.30:10900", "游戏详情页")
)

type H5GameHandler struct {
}

// 推荐游戏列表
func (h *H5GameHandler) GetRecommendGames(ctx *server.Context) (interface{}, error) {

	listCache, err := cache.GetH5GamesListCache()
	if err != nil && !errors.Is(err, redis.ErrNil) {
		log.Err("GetH5GamesListCacheErr", err.Error())
	}

	if len(listCache) > 0 {
		return listCache, nil
	}

	querySql := "select " + formatStruct.ParseStructFields(&model.H5Game{}).ColsToString() +
		" from `h5game_list` where status=1 order by `weight` desc limit ?"
	rows, err := db.DB().Query(querySql, recommendNum)
	if err != nil {
		log.Err(fmt.Sprintf("%v %+v", querySql, err))
		return []model.H5Game{}, nil
	}
	defer rows.Close()

	list := []model.H5Game{}
	for rows.Next() {
		item := model.H5Game{}
		if err = rows.Scan(formatStruct.ParseStructFields(&item).GetPtrs()...); err != nil {
			log.Err(fmt.Sprintf("%v %+v", querySql, err))
			break
		}
		//https://{domain}/detail.html?id={id}  游戏详情页地址格式
		item.Url = fmt.Sprintf("%v/detail.html?id=%v", gameDomain, item.Id)
		list = append(list, item)
	}

	if len(list) > 0 {
		if err = cache.SetH5GamesListCache(list); err != nil {
			log.Err("SetH5GamesListCacheErr", err.Error())
		}
	}

	return list, nil
}
