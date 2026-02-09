package handler

import (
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
            if item.Name == "发现" {
                continue
            }
            list = append(list, item)
        }

        if len(list) > 0 {
            if err = cache.SetModuleConfigListCacheOld(list); err != nil {
                log.Err("SetModuleConfigListCacheErr", err)
            }
        }
    }

    allLanguageList := getLanguageList()
    if langlist, ok := allLanguageList[int64(langId)]; ok {
        for index := range list {
            if translate, exist := langlist[list[index].Id]; exist {
                list[index].Name = translate
            }
        }
    }

    return list, nil
}

// 获取模块信息
func (c *ConfigHandler) GetModuleInfo(ctx *server.Context) (interface{}, error) {
    var (
        querySQL string
    )
    req := []common.CheckArgMap{
        {Key: "module_id", Msg: "缺少模块ID参数"},
    }
    err := common.CheckArgRequired(ctx.Args, req...)
    if err != nil {
        return nil, err
    }
    moduleId := ctx.Args.Get("module_id")
    info := cache.GetModuleConfigInfoCache(moduleId)
    if info != (model.ModuleConfigInfo{}) {
        return info, nil
    }
    querySQL = `SELECT html_url,redirect_type FROM module_config WHERE id=?;`
    _ = db.DB().QueryRow(querySQL, moduleId).Scan(&info.HtmlUrl, &info.RedirectType)

    // 写入缓存
    cache.SetModuleConfigInfoCache(moduleId, info)
    return info, nil
}

func GetModuleConfigHtmlUrl(moduleId string) string {
    var HtmlUrl string
    querySQL := `SELECT html_url FROM module_config WHERE id=?;`
    _ = db.DB().QueryRow(querySQL, moduleId).Scan(&HtmlUrl)
    return HtmlUrl
}

func getLanguageList() map[int64]map[int64]string {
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

/************* V1接口 ****************/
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
    lang := ctx.Args.Get("lang")
    filedKeys, filedValue := parseUrlData([]string{"channel", "region", "lang"},
        []string{"cl.channel_id", "cla.country_code", "cla.lang_code"}, ctx.Args)

    // 查看缓存
    key := fmt.Sprintf("%v-%v-%v", filedValue[0], filedValue[1], filedValue[2])
    list := cache.GetModuleConfigListCache(key)

    // 默认参数
    filedKeys = append(filedKeys, "mt.status", "mt.deleted", "cl.status", "cla.deleted")
    filedValue = append(filedValue, 1, 0, 1, 0)

    // 缓存没有记录
    if len(list) == 0 {
        // 拼接 where
        where := common.GetWhereStr(filedKeys)

        count := 0
        var queryCountSQL = "SELECT count(*) AS count FROM module_template_detail mtd JOIN module_template mt ON mtd.template_id=mt.id " +
            "AND mtd.record_id=-1 JOIN channel_list cl ON mt.channel_id=cl.id JOIN country_language cla ON mt.country_lang_id=cla.id " + where
        _ = db.DB().QueryRow(queryCountSQL, filedValue...).Scan(&count)

        if count == 0 {
            //判断是否存在通用语言模板
            var commonCount = 0
            var queryCommonCountSQL = "SELECT count(*) AS count FROM module_template mt JOIN country_language cla ON mt.country_lang_id=cla.id " +
                "WHERE mt.is_default=1 AND cla.lang_code=?"
            _ = db.DB().QueryRow(queryCommonCountSQL, filedValue[2]).Scan(&commonCount)
            // 不存在使用默认英文
            if commonCount == 0 {
                lang = "en"
            }
            // 通用模板
            queryfiledValue = append(queryfiledValue, lang)
            querySQL = "SELECT " + formatStruct.ParseStructFields(&model.ModuleConfigData{}, "n.content").ColsToString() +
                " FROM module_template_detail mtd JOIN module_template mt ON mtd.template_id=mt.id AND mtd.record_id=-1 " +
                "JOIN module_config mc ON mc.id = mtd.module_id JOIN country_language cla ON mt.country_lang_id=cla.id " +
                "WHERE cla.lang_code=? AND mt.status=1 AND mt.deleted=0 AND mt.is_default=1 ORDER BY mtd.weight DESC;"
        } else {
            queryfiledValue = append(queryfiledValue, filedValue...)
            querySQL = "SELECT " + formatStruct.ParseStructFields(&model.ModuleConfigData{}, "n.content").ColsToString() +
                " FROM module_template_detail mtd JOIN module_template mt ON mtd.template_id=mt.id AND mtd.record_id=-1 " +
                "JOIN module_config mc ON mc.id = mtd.module_id JOIN channel_list cl ON mt.channel_id=cl.id " +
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
            //if region == "TW" || region == "HK" {
            //	lang = "zh-hant"
            //}
            if alias := getModuleAlias(info.Id, ctx.Args.Get("lang")); alias != "" {
                info.Name = alias
            }
            list = append(list, info)
        }
        if len(list) == 0 {
            return list, nil
        }
        // 写入缓存
        cache.SetModuleConfigListCache(key, list)
    }

    return configListMiddleware(ctx, list), nil
}

func configListMiddleware(ctx *server.Context, list []*model.ModuleConfigData) []*model.ModuleConfigData {
    // 版本低于5.1, 去掉应用市场模块
    if androidSDK := ctx.Args.Get("android_sdk"); androidSDK != "" {
        if sdk, _ := strconv.Atoi(androidSDK); sdk < 22 {
            result := list[:0]
            appsModuleId := func() int64 {
                var (
                    moduleId int64
                )
                _ = db.DB().QueryRow("SELECT id FROM module_config WHERE en_alias='apps'").Scan(&moduleId)
                return moduleId
            }()
            for _, u := range list {
                if appsModuleId != -1 && u.Id != appsModuleId {
                    result = append(result, u)
                }
            }
            list = result
        }
    }

    return list
}

func getModuleAlias(moduleId int64, langCode string) string {
    alias := ""
    querySQL := "SELECT translate AS alias FROM module_language ml JOIN lang la ON  ml.lang_id=la.id WHERE ml.module_id=? AND la.short=?;"
    _ = db.DB().QueryRow(querySQL, moduleId, langCode).Scan(&alias)

    return alias
}

// 获取配置项
func (c *ModuleHandler) GetModuleSearch(ctx *server.Context) (interface{}, error) {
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
    lang := ctx.Args.Get("lang")
    filedKeys, filedValue := parseUrlData([]string{"channel", "region", "lang"},
        []string{"cl.channel_id", "cla.country_code", "cla.lang_code"}, ctx.Args)

    // 查看缓存
    key := fmt.Sprintf("%v-%v-%v", filedValue[0], filedValue[1], filedValue[2])
    info := cache.GetModuleSearchCache(key)

    // 默认参数
    filedKeys = append(filedKeys, "mt.status", "mt.deleted", "cl.status", "cla.deleted")
    filedValue = append(filedValue, 1, 0, 1, 0)

    // 缓存没有记录
    if info == (model.ModuleSearch{}) {
        // 拼接 where
        where := common.GetWhereStr(filedKeys)
        count := 0
        var queryCountSQL = "SELECT count(*) AS count FROM module_template mt JOIN channel_list cl ON mt.channel_id=cl.id " +
            "JOIN country_language cla ON mt.country_lang_id=cla.id " + where
        _ = db.DB().QueryRow(queryCountSQL, filedValue...).Scan(&count)

        if count == 0 {
            //判断是否存在通用语言模板
            var commonCount = 0
            var queryCommonCountSQL = "SELECT count(*) AS count FROM module_template mt JOIN country_language cla ON mt.country_lang_id=cla.id " +
                "WHERE mt.is_default=1 AND cla.lang_code=?"
            _ = db.DB().QueryRow(queryCommonCountSQL, lang).Scan(&commonCount)
            // 不存在使用默认英文
            if commonCount == 0 {
                lang = "en"
            }
            // 通用模板
            queryfiledValue = append(queryfiledValue, lang)
            querySQL = "SELECT " + formatStruct.ParseStructFields(&model.ModuleSearch{}).ColsToString() +
                " FROM module_template mt JOIN country_language cla ON mt.country_lang_id=cla.id " +
                "LEFT JOIN module_search_engine mse ON mse.module_template_id=mt.id " +
                "WHERE mt.status=1 AND mt.deleted=0 AND cla.lang_code=? AND mt.is_default=1;"
        } else {
            queryfiledValue = append(queryfiledValue, filedValue...)
            querySQL = "SELECT " + formatStruct.ParseStructFields(&model.ModuleSearch{}).ColsToString() +
                " FROM module_template mt JOIN channel_list cl ON mt.channel_id=cl.id JOIN country_language cla ON mt.country_lang_id=cla.id " +
                "LEFT JOIN module_search_engine mse ON mse.module_template_id=mt.id " + where
        }

        err = db.DB().QueryRow(querySQL, queryfiledValue...).Scan(&info.EngineUrl, &info.RedirectType)
        if err != nil {
            log.Err(err)
            return nil, err
        }
        // 写入缓存
        cache.SetModuleSearchCache(key, info)
    }
    return info, nil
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
        {Key: "module", Msg: "缺少模块ID"},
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
    key := fmt.Sprintf("%v-%v-%v-%v", filedValue[0], filedValue[1], filedValue[2], filedValue[3])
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
        where := common.GetWhereStr(filedKeys)
        count := 0
        var queryCountSQL = "SELECT count(*) AS count FROM module_template_detail mtd JOIN module_template mt ON mtd.template_id=mt.id " +
            "AND mtd.record_id<>-1 JOIN channel_list cl ON mt.channel_id=cl.id JOIN country_language cla ON mt.country_lang_id=cla.id " + where
        _ = db.DB().QueryRow(queryCountSQL, filedValue...).Scan(&count)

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
            querySQL = "SELECT " + formatStruct.ParseStructFields(&model.Discover{}).ColsToString() +
                " FROM module_template_detail mtd JOIN module_template mt ON mtd.template_id=mt.id AND mtd.record_id<>-1 " +
                "JOIN country_language cla ON mt.country_lang_id=cla.id JOIN module_config mc ON mc.id=mtd.record_id " +
                "WHERE mt.status=1 AND mt.deleted=0 AND mtd.module_id=? AND cla.lang_code=? AND mt.is_default=1 ORDER BY mtd.weight DESC LIMIT ?;"
        } else {
            queryfiledValue = append(queryfiledValue, filedValue...)
            querySQL = "SELECT " + formatStruct.ParseStructFields(&model.Discover{}).ColsToString() +
                " FROM module_template_detail mtd JOIN module_template mt ON mtd.template_id=mt.id AND mtd.record_id<>-1 " +
                "JOIN channel_list cl ON mt.channel_id=cl.id JOIN country_language cla ON mt.country_lang_id=cla.id " +
                "JOIN module_config mc ON mc.id=mtd.record_id " + where + " ORDER BY mtd.weight DESC LIMIT ?;"
        }

        rows, err := db.DB().Query(querySQL, append(queryfiledValue, limit)...)
        if err != nil {
            log.Err(fmt.Sprintf("%v %+v", ctx.Args.Get("_ip"), err))
            return nil, err
        }
        defer rows.Close()
        for rows.Next() {
            info := &model.Discover{}
            if err = rows.Scan(formatStruct.ParseStructFields(info, "n.content").GetPtrs()...); err != nil {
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

type TagContentHandler struct {
}

// 获取语言标签内容列表
func (c *TagContentHandler) GetTagContentList(ctx *server.Context) (interface{}, error) {
    var (
        querySQL   string
        filedKeys  []string
        filedValue []interface{}
        langName   string
    )
    // 传入参数
    if ctx.Args.Get("lang") == "" {
        langName = "en"
    } else {
        langName = ctx.Args.Get("lang")
    }

    // 查看缓存
    key := langName
    list := cache.GetTagContentListCache(key)

    // 默认参数
    filedKeys = append(filedKeys, "cla.lang_code", "mt.status")
    filedValue = append(filedValue, langName, 1)

    // 缓存没有记录
    if len(list) == 0 {
        querySQL = "SELECT name,COALESCE( MAX(CASE WHEN src = 1 THEN content_translate END),MAX(CASE WHEN src = 2 THEN content_translate END)) " +
            "AS content_translate FROM ((SELECT tc.name,tcl.translate AS content_translate,1 AS src FROM tag_content tc " +
            "LEFT JOIN tag_content_language tcl ON tcl.tag_id=tc.id LEFT JOIN lang l ON tcl.lang_id=l.id WHERE l.short=? AND tc.status=1) " +
            "UNION ALL SELECT name,default_translate AS content_translate,2 AS src FROM tag_content WHERE status=1) l1 GROUP BY name;"

        rows, err := db.DB().Query(querySQL, langName)
        if err != nil {
            log.Err(fmt.Sprintf("%v %+v", ctx.Args.Get("_ip"), err))
            return nil, err
        }
        defer rows.Close()
        for rows.Next() {
            info := &model.TagContentTranslate{}
            if err = rows.Scan(formatStruct.ParseStructFields(info).GetPtrs()...); err != nil {
                log.Err(err)
                continue
            }
            list = append(list, info)
        }
        if len(list) == 0 {
            return list, nil
        }
        // 写入缓存
        cache.SetTagContentListCache(key, list)
    }
    return list, nil
}

// 获取所有语言标签列表
func (c *TagContentHandler) GetAllTagContentList(ctx *server.Context) (interface{}, error) {
    var (
        querySQL   string
        filedKeys  []string
        filedValue []interface{}
        langName   string
        // list       []*model.TagContentAllTranslate
    )
    // 查看缓存
    list := cache.GetTagContentAllListCache()
    // 默认参数
    filedKeys = append(filedKeys, "cla.lang_code", "mt.status")
    filedValue = append(filedValue, langName, 1)
    // res := make(map[string][]*model.TagContentAllTranslate)
    // 缓存没有记录
    if list == nil {
        list = make(map[string][]*model.TagContentAllTranslate)
        querySQL = "SELECT " + formatStruct.ParseStructFields(&model.TagContentAllTranslate{}).ColsToString() +
            " FROM tag_content tc JOIN tag_content_language tcl ON tcl.tag_id=tc.id JOIN lang l ON tcl.lang_id=l.id WHERE tc.status=1"

        rows, err := db.DB().Query(querySQL)
        if err != nil {
            log.Err(err)
            return nil, err
        }
        defer rows.Close()
        for rows.Next() {
            info := &model.TagContentAllTranslate{}
            if err = rows.Scan(formatStruct.ParseStructFields(info).GetPtrs()...); err != nil {
                log.Err(err)
                continue
            }
            if _, ok := list[info.Lang]; ok {
                list[info.Lang] = append(list[info.Lang], info)
            } else {
                var item []*model.TagContentAllTranslate
                item = append(item, info)
                list[info.Lang] = item
            }
            // list = append(list, info)
        }
        // 写入缓存
        cache.SetTagContentAllListCache(list)
    }
    return list, nil
}
