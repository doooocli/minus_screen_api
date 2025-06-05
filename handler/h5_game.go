package handler

import (
	"fmt"
	"go.manyji.com/lib/config"
	"go.manyji.com/lib/formatStruct"
	"go.manyji.com/lib/log"
	"minus_screen_api/internal/db"
	"minus_screen_api/internal/model"
	"minus_screen_api/internal/server"
)

var (
	recommendNum = *config.Int("games.recommend", 8, "游戏推荐数量")
	//https://{domain}.com/detail.html?id={id}  游戏详情页地址格式
	gameDomain = *config.String("games.domain", "http://192.168.1.30:10900/detail.html?id=", "游戏详情页")
)

type H5GameHandler struct {
}

// 推荐游戏列表
func (h *H5GameHandler) GetRecommendGames(ctx *server.Context) (interface{}, error) {

	querySql := "select " + formatStruct.ParseStructFields(&model.H5Game{}).ColsToString() +
		" from `h5game_list` where status=1 order by `weight` desc limit ?"
	rows, err := db.DB().Query(querySql, recommendNum)
	if err != nil {
		log.Err(fmt.Sprintf("%v %+v", querySql, err))
		return nil, err
	}
	defer rows.Close()

	list := []model.H5Game{}
	for rows.Next() {
		item := model.H5Game{}
		if err = rows.Scan(formatStruct.ParseStructFields(&item).GetPtrs()...); err != nil {
			log.Err(fmt.Sprintf("%v %+v", querySql, err))
			return nil, err
		}
		item.Url = fmt.Sprintf("%v%v", gameDomain, item.Id)
		list = append(list, item)
	}

	return list, nil
}
