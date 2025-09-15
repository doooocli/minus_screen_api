package handler

import (
    "bytes"
    "errors"
    "fmt"
    "go.manyji.com/lib/formatStruct"
    "go.manyji.com/lib/log"
    "go.manyji.com/lib/redis"
    "minus_screen_api/cache"
    "minus_screen_api/internal/common"
    "minus_screen_api/internal/db"
    "minus_screen_api/internal/model"
    "minus_screen_api/internal/server"
    libcom "minus_screen_api/internal/server/com"
    "strconv"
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

    listCache, err := cache.GetModuleConfigListCacheOld()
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
            if err = cache.SetModuleConfigListCacheOld(list); err != nil {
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

type ModuleHandler struct {
}

func (c *ModuleHandler) GetConfigList(ctx *server.Context) (interface{}, error) {
    var (
        querySQL        string
        queryfiledValue []interface{}
    )
    req := []common.CheckArgMap{
        {Key: "channel", Msg: "缺少渠道参数"},
        {Key: "region", Msg: "缺少国家地区参数"},
        {Key: "lang", Msg: "缺少语言参数"},
    }
    err := common.CheckArgRequired(ctx.Args, req...)
    if err != nil {
        return nil, err
    }
    // 传入参数
    filedKeys, filedValue := parseUrlData([]string{"channel", "region", "lang"},
        []string{"cl.channel_id", "cla.country_code", "cla.lang_code"}, ctx.Args)

    // 查看缓存
    key := fmt.Sprintf("%v-%v-%v", filedValue...)
    list := cache.GetModuleConfigListCache(key)

    // 默认参数
    filedKeys = append(filedKeys, "mt.status", "mt.deleted", "cl.status", "cla.deleted")
    filedValue = append(filedValue, 1, 0, 1, 0)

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
            "AND mtd.record_id=-1 JOIN channel_list cl ON mt.channel_id=cl.id JOIN country_language cla ON mt.country_lang_id=cla.id " + where
        db.DB().QueryRow(queryCountSQL, filedValue...).Scan(&count)

        if count == 0 {
            // 通用模板
            querySQL = "SELECT " + formatStruct.ParseStructFields(&model.ModuleConfigData{}, "n.content").ColsToString() +
                " FROM module_template_detail mtd JOIN module_template mt ON mtd.template_id=mt.id AND mtd.record_id=-1 JOIN module_config mc " +
                "ON mc.id = mtd.module_id AND mc.status = 1 WHERE mt.status=1 AND mt.deleted=0 AND mt.is_default=1 ORDER BY mtd.weight DESC;"
        } else {
            queryfiledValue = append(queryfiledValue, filedValue...)
            querySQL = "SELECT " + formatStruct.ParseStructFields(&model.ModuleConfigData{}, "n.content").ColsToString() +
                " FROM module_template_detail mtd JOIN module_template mt ON mtd.template_id=mt.id AND mtd.record_id=-1 " +
                "JOIN module_config mc ON mc.id = mtd.module_id AND mc.status = 1 JOIN channel_list cl ON mt.channel_id=cl.id " +
                "JOIN country_language cla ON mt.country_lang_id=cla.id " + where + " ORDER BY mtd.weight DESC;"
        }

        rows, err := db.DB().Query(querySQL, queryfiledValue...)
        if err != nil {
            log.Err(fmt.Sprintf("%v %+v", ctx.Args.Get("_ip"), err))
            return nil, err
        }
        defer rows.Close()
        for rows.Next() {
            info := &model.ModuleConfigData{}
            if err := rows.Scan(formatStruct.ParseStructFields(info, "n.content").GetPtrs()...); err != nil {
                log.Err(err)
                continue
            }
            list = append(list, info)
        }
        if len(list) == 0 {
            return list, nil
        }
        // 写入缓存
        cache.SetModuleConfigListCache(key, list)
    }
    return list, nil
}

// DiscoverHandler 发现模块
type DiscoverHandler struct {
}

func (c *DiscoverHandler) GetDiscoverList(ctx *server.Context) (interface{}, error) {
    var (
        limit           int
        querySQL        string
        queryfiledValue []interface{}
    )
    req := []common.CheckArgMap{
        {Key: "channel", Msg: "缺少渠道参数"},
        {Key: "region", Msg: "缺少国家地区参数"},
        {Key: "lang", Msg: "缺少语言参数"},
    }
    err := common.CheckArgRequired(ctx.Args, req...)
    if err != nil {
        return nil, err
    }
    // 传入参数
    filedKeys, filedValue := parseUrlData([]string{"module", "channel", "region", "lang"},
        []string{"mtd.module_id", "cl.channel_id", "cla.country_code", "cla.lang_code"}, ctx.Args)

    // 查看缓存
    key := fmt.Sprintf("%v-%v-%v", filedValue...)
    list := cache.GetDiscoverListCache(key)

    // 默认参数
    filedKeys = append(filedKeys, "mt.status", "mt.deleted", "cl.status", "cla.deleted")
    filedValue = append(filedValue, 1, 0, 1, 0)
    // 处理num
    if n := ctx.Args.Get("num"); n == "" {
        limit = 2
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
            "AND mtd.record_id<>-1 JOIN channel_list cl ON mt.channel_id=cl.id JOIN country_language cla ON mt.country_lang_id=cla.id " + where
        db.DB().QueryRow(queryCountSQL, filedValue...).Scan(&count)

        if count == 0 {
            // 通用模板
            queryfiledValue = append(queryfiledValue, filedValue[0])
            querySQL = "SELECT " + formatStruct.ParseStructFields(&model.Discover{}).ColsToString() +
                " FROM module_template_detail mtd JOIN module_template mt ON mtd.template_id=mt.id AND " +
                "mtd.record_id<>-1 JOIN module_config mc ON mc.id=mtd.record_id WHERE mt.status=1 AND mt.deleted=0 AND " +
                "mtd.module_id=? AND mt.is_default=1 ORDER BY mtd.weight DESC LIMIT ?;"
        } else {
            queryfiledValue = append(queryfiledValue, filedValue...)
            querySQL = "SELECT " + formatStruct.ParseStructFields(&model.Discover{}).ColsToString() +
                " FROM module_template_detail mtd JOIN module_template mt ON mtd.template_id=mt.id AND " +
                "mtd.record_id<>-1 JOIN channel_list cl ON mt.channel_id=cl.id JOIN country_language cla ON " +
                "mt.country_lang_id=cla.id JOIN module_config mc ON mc.id=mtd.record_id " + where + " ORDER BY mtd.weight DESC LIMIT ?;"
        }

        rows, err := db.DB().Query(querySQL, append(queryfiledValue, limit)...)
        if err != nil {
            log.Err(fmt.Sprintf("%v %+v", ctx.Args.Get("_ip"), err))
            return nil, err
        }
        defer rows.Close()
        for rows.Next() {
            info := &model.Discover{}
            if err := rows.Scan(formatStruct.ParseStructFields(info, "n.content").GetPtrs()...); err != nil {
                log.Err(err)
                continue
            }
            list = append(list, info)
        }
        if len(list) == 0 {
            return list, nil
        }
        // 写入缓存
        cache.SetDiscoverListCache(key, list)
    } else {
        if len(list) > limit {
            return list[0:limit], nil
        }
    }
    return list, nil
}
