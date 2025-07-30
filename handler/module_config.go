package handler

import (
	"errors"
	"fmt"
	"go.manyji.com/lib/formatStruct"
	"go.manyji.com/lib/log"
	"go.manyji.com/lib/redis"
	"minus_screen_api/cache"
	"minus_screen_api/internal/db"
	"minus_screen_api/internal/model"
	"minus_screen_api/internal/server"
	libcom "minus_screen_api/internal/server/com"
	"strings"
)

type ConfigHandler struct {
}

func (c *ConfigHandler) GetConfigList(ctx *server.Context) (interface{}, error) {

	var (
		lang = "en"
		list = []model.ModuleConfig{}
	)

	if ctx.Args.Get("lang") != "" {
		lang = strings.ToLower(ctx.Args.Get("lang"))
	}

	langId, _ := cache.GetLang(lang)

	listCache, err := cache.GetModuleConfigListCache()
	if err != nil && errors.Is(err, redis.ErrNil) {
		log.Err("GetModuleConfigListCacheErr", err.Error())
	}

	if len(listCache) > 0 {
		list = listCache
	} else {
		querySql := "select " + formatStruct.ParseStructFields(&model.ModuleConfig{}).ColsToString() +
			" from `module_config` where status=1" +
			" order by `weight` desc"
		rows, err := db.DB().Query(querySql)
		if err != nil {
			log.Err(fmt.Sprintf("%v %+v", querySql, err))
			return nil, err
		}
		defer rows.Close()

		for rows.Next() {
			item := model.ModuleConfig{}
			if err = rows.Scan(formatStruct.ParseStructFields(&item).GetPtrs()...); err != nil {
				log.Err(fmt.Sprintf("%v %+v", querySql, err))
				return nil, err
			}
			list = append(list, item)
		}

		if len(list) > 0 {
			if err = cache.SetModuleConfigListCache(list); err != nil {
				log.Err("SetModuleConfigListCacheErr", err)
			}
		}
	}

	allLanguageList := c.getLanguageList()
	if langlist, ok := allLanguageList[int64(langId)]; ok {
		for index := range list {
			if translate, exist := langlist[list[index].Id]; exist {
				list[index].Name = translate
			}
		}
	}

	return list, nil
}

func (c *ConfigHandler) getLanguageList() map[int64]map[int64]string {

	languageCache, err := cache.GetModuleLanguageCache()
	if err != nil && errors.Is(err, redis.ErrNil) {
		log.Err("getLanguageListErr", err.Error())
	}

	if languageCache != nil {
		return languageCache
	}

	resp := make(map[int64]map[int64]string)

	querySql := "select " + formatStruct.ParseStructFields(&model.ModuleLanguage{}).ColsToString() +
		" from `module_language`"
	rows, err := db.DB().Query(querySql)
	if err != nil {
		log.Err(fmt.Sprintf("%v %+v", querySql, err))
		return nil
	}
	defer rows.Close()

	list := []model.ModuleLanguage{}
	for rows.Next() {
		item := model.ModuleLanguage{}
		if err = rows.Scan(formatStruct.ParseStructFields(&item).GetPtrs()...); err != nil {
			log.Err(fmt.Sprintf("%v %+v", querySql, err))
			return nil
		}
		list = append(list, item)
	}

	for _, v := range list {
		if itemList, ok := resp[v.LangId]; ok {
			itemList[v.ModuleId] = v.Translate
		} else {
			resp[v.LangId] = map[int64]string{
				v.ModuleId: v.Translate,
			}
		}
	}

	if len(list) > 0 {
		if err = cache.SetModuleLanguageCache(list); err != nil {
			log.Err("SetModuleLanguageCacheErr", err)
		}
	}

	return resp
}

// 获取配置项
func (c *ConfigHandler) GetConfigOption(ctx *server.Context) (interface{}, error) {
	option, err := cache.GetModuleConfigOptionCache()
	if err != nil {
		log.Err("GetConfigOption", err.Error())
	}
	if option == "" {
		sql := "select config from `module_form_config` where id = 1"
		err = db.DB().QueryRow(sql).Scan(&option)
		if err != nil {
			log.Err(fmt.Sprintf("GetConfigOption %s %+v", sql, err))
			return nil, err
		}
		cache.SetModuleConfigOptionCache(option)
	}
	res := map[string]interface{}{}
	libcom.JsonDecode(option, &res)
	return res, nil
}
