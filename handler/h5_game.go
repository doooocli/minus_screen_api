package handler

import (
	"bytes"
	"errors"
	"fmt"
	"go.manyji.com/lib/config"
	"go.manyji.com/lib/formatStruct"
	"go.manyji.com/lib/log"
	"go.manyji.com/lib/redis"
	"minus_screen_api/cache"
	"minus_screen_api/internal/common"
	"minus_screen_api/internal/db"
	"minus_screen_api/internal/model"
	"minus_screen_api/internal/server"
	"strconv"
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

type GameHandler struct {
}

func (h *GameHandler) GetRecommendGames(ctx *server.Context) (interface{}, error) {
	var (
		limit           int
		querySQL        string
		queryfiledValue []interface{}
	)

	req := []common.CheckArgMap{
		{Key: "channel", Msg: "缺少渠道参数"},
		{Key: "region", Msg: "缺少国家地区参数"},
		{Key: "lang", Msg: "缺少语言参数"},
		{Key: "module", Msg: "缺少模块ID"},
	}
	err := common.CheckArgRequired(ctx.Args, req...)
	if err != nil {
		return nil, err
	}
	// 传入参数
	region := ctx.Args.Get("region")
	filedKeys, filedValue := parseUrlData([]string{"module", "channel", "lang"},
		[]string{"mtd.module_id", "cl.channel_id", "cla.lang_code"}, ctx.Args)

	// 查看缓存
	key := fmt.Sprintf("%v-%v-%v-%v", filedValue[0], filedValue[1], region, filedValue[2])
	list := cache.GetH5GameListCache(key)

	// 默认参数
	filedKeys = append(filedKeys, "mt.status", "mt.deleted", "cl.status", "cla.deleted")
	filedValue = append(filedValue, 1, 0, 1, 0)
	// 处理num
	if n := ctx.Args.Get("num"); n == "" {
		limit = 5
	} else {
		limit, err = strconv.Atoi(n)
		if err != nil {
			return nil, err
		}
	}

	// 缓存没有记录
	if len(list) == 0 {
		// 拼接 where
		var buffer bytes.Buffer
		if len(filedKeys) > 0 {
			for index, filed := range filedKeys {
				if index == 0 {
					buffer.WriteString(" Where ")
				} else {
					buffer.WriteString(" And ")
				}

				buffer.WriteString(filed)
				buffer.WriteString(" = ?")
			}
		}
		where := buffer.String()

		count := 0
		var queryCountSQL = "SELECT count(*) AS count FROM module_template_detail mtd JOIN module_template mt ON mtd.template_id=mt.id " +
			"AND mtd.record_id<>-1 JOIN channel_list cl ON mt.channel_id=cl.id JOIN country_language cla ON mt.country_lang_id=cla.id " +
			where + " AND cla.country_code=? "
		db.DB().QueryRow(queryCountSQL, append(filedValue, region)...).Scan(&count)

		if count == 0 {
			// 通用模板
			region = "TY"
			//queryfiledValue = append(queryfiledValue, filedValue[0])
			//querySQL = "SELECT " + formatStruct.ParseStructFields(&model.GameTData{}).ColsToString() +
			//	" FROM module_template_detail mtd JOIN module_template mt ON mtd.template_id=mt.id AND " +
			//	"mtd.record_id<>-1 JOIN h5game_list hl ON mtd.record_id=hl.id WHERE mt.status=1 AND mt.deleted=0 AND " +
			//	"mtd.module_id=? AND mt.is_default=1 ORDER BY mtd.weight DESC LIMIT ?;"
		}
		queryfiledValue = append(queryfiledValue, filedValue...)
		querySQL = "SELECT " + formatStruct.ParseStructFields(&model.GameTData{}).ColsToString() +
			" FROM module_template_detail mtd JOIN module_template mt ON mtd.template_id=mt.id AND " +
			"mtd.record_id<>-1 JOIN channel_list cl ON mt.channel_id=cl.id JOIN country_language cla ON " +
			"mt.country_lang_id=cla.id JOIN h5game_list hl ON mtd.record_id=hl.id " + where +
			" AND cla.country_code=? ORDER BY mtd.weight DESC LIMIT ?;"

		rows, err := db.DB().Query(querySQL, append(queryfiledValue, region, limit)...)
		if err != nil {
			log.Err(fmt.Sprintf("%v %+v", ctx.Args.Get("_ip"), err))
			return nil, err
		}
		defer rows.Close()
		var rank int64
		for rows.Next() {
			rank++
			info := &model.GameTData{}
			if err = rows.Scan(formatStruct.ParseStructFields(info).GetPtrs()...); err != nil {
				log.Err(err)
				return nil, err
			}
			list = append(list, info)
		}
		// 写入缓存
		cache.SetH5GameListCache(key, list)
	} else {
		if len(list) > limit {
			return list[0:limit], nil
		}
	}

	return list, nil
}
