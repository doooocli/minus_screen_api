package handler

import (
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

type MiniProgramTemplateHandler struct {
}

func (h *MiniProgramTemplateHandler) GetRecommendPrograms(ctx *server.Context) (interface{}, error) {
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
	filedKeys, filedValue := parseUrlData([]string{"module", "channel", "region", "lang"},
		[]string{"mtd.module_id", "cl.channel_id", "cla.country_code", "cla.lang_code"}, ctx.Args)

	// 查看缓存
	key := fmt.Sprintf("%v-%v-%v-%v", filedValue[0], filedValue[1], filedValue[2], filedValue[3])
	list := cache.GetMiniProgramsTemplateCache(key)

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
		where := common.GetWhereStr(filedKeys)
		count := 0
		var queryCountSQL = "SELECT count(*) AS count FROM module_template_detail mtd JOIN module_template mt ON mtd.template_id=mt.id " +
			"AND mtd.record_id<>-1 JOIN channel_list cl ON mt.channel_id=cl.id JOIN country_language cla ON mt.country_lang_id=cla.id " + where
		db.DB().QueryRow(queryCountSQL, filedValue...).Scan(&count)

		if count == 0 {
			//判断是否存在通用语言模板
			var langCode = filedValue[3]
			var commonCount = 0
			var queryCommonCountSQL = "SELECT count(*) AS count FROM module_template mt JOIN country_language cla ON mt.country_lang_id=cla.id " +
				"WHERE mt.is_default=1 AND cla.lang_code=?"
			_ = db.DB().QueryRow(queryCommonCountSQL, filedValue[3]).Scan(&commonCount)
			// 不存在使用默认英文
			if commonCount == 0 {
				langCode = "en"
			}
			// 通用模板
			queryfiledValue = append(queryfiledValue, filedValue[0], langCode)
			querySQL = "SELECT " + formatStruct.ParseStructFields(&model.MiniProgramTData{}).ColsToString() +
				" FROM module_template_detail mtd JOIN module_template mt ON mtd.template_id=mt.id AND mtd.record_id<>-1 " +
				"JOIN country_language cla ON mt.country_lang_id=cla.id JOIN mini_program_list mpl ON mtd.record_id=mpl.id AND mpl.status=1 " +
				"WHERE mt.status=1 AND mt.deleted=0 AND mtd.module_id=? AND cla.lang_code=? AND mt.is_default=1 ORDER BY mtd.weight DESC LIMIT ?;"
		} else {
			queryfiledValue = append(queryfiledValue, filedValue...)
			querySQL = "SELECT " + formatStruct.ParseStructFields(&model.MiniProgramTData{}).ColsToString() +
				" FROM module_template_detail mtd JOIN module_template mt ON mtd.template_id=mt.id AND mtd.record_id<>-1 " +
				"JOIN channel_list cl ON mt.channel_id=cl.id JOIN country_language cla ON mt.country_lang_id=cla.id " +
				"JOIN mini_program_list mpl ON mtd.record_id=mpl.id AND mpl.status=1 " + where + " ORDER BY mtd.weight DESC LIMIT ?;"
		}

		rows, err := db.DB().Query(querySQL, append(queryfiledValue, limit)...)
		if err != nil {
			log.Err(fmt.Sprintf("%v %+v", ctx.Args.Get("_ip"), err))
			return nil, err
		}
		defer rows.Close()
		var rank int64
		for rows.Next() {
			rank++
			info := &model.MiniProgramTData{}
			if err = rows.Scan(formatStruct.ParseStructFields(info).GetPtrs()...); err != nil {
				log.Err(err)
				return nil, err
			}
			info.Download = fmt.Sprintf("%v%v", assetsDomain, info.Download)
			info.Icon = fmt.Sprintf("%v%v", assetsDomain, info.Icon)
			list = append(list, info)
		}
		// 写入缓存
		cache.SetMiniProgramsTemplateCache(key, list)
	} else {
		if len(list) > limit {
			return list[0:limit], nil
		}
	}

	return list, nil
}
