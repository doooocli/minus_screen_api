package handler

import (
    "errors"
    "fmt"
    "go.manyji.com/lib/config"
    "go.manyji.com/lib/formatStruct"
    "go.manyji.com/lib/log"
    "go.manyji.com/lib/util/convert"
    "math/rand"
    "minus_screen_api/cache"
    "minus_screen_api/internal/common"
    "minus_screen_api/internal/db"
    "minus_screen_api/internal/model"
    "minus_screen_api/internal/server"
    "minus_screen_api/pkg/errorMsg"
    "strconv"
    "strings"
    "time"
)

type NewsHandlerOld struct {
}

var (
    newsDomain = *config.String("news.domain", "http://192.168.1.30:10920", "新闻详情页")
)

// 获取精选资讯
func (h *NewsHandlerOld) GetChoiceNews(ctx *server.Context) (interface{}, error) {
    var (
        num    = 5
        module = 1
        lang   = "en"
    )
    if ctx.Args.Has("num") && ctx.Args.Get("num") != "" {
        num = convert.Atoi(ctx.Args.Get("num"))
    }
    if ctx.Args.Has("module") && ctx.Args.Get("module") != "" {
        module = convert.Atoi(ctx.Args.Get("module"))
    }
    if ctx.Args.Has("lang") && ctx.Args.Get("lang") != "" {
        lang = ctx.Args.Get("lang")
    }
    langId, _ := cache.GetLang(lang)
    list, err := cache.GetChoiceNewsCacheOld(module, langId)
    if err != nil {
        return nil, errors.New(errorMsg.DataError)
    }
    if num >= len(list) {
        return map[string]interface{}{
            "list": list,
        }, nil
    }
    randArr := randomNumbers(0, len(list)-1, num)
    result := []*model.NewsData{}
    for _, i := range randArr {
        item := list[i]
        item.Views, _ = cache.GetNewsViewsCache(item.Id)
        result = append(result, item)
    }
    return map[string]interface{}{
        "list": result,
    }, nil
}

// 生成随机数数组
func randomNumbers(min, max, n int) []int {
    if max <= min || n <= 0 || n > max-min {
        return []int{}
    }
    result := make([]int, 0, n)
    seen := make(map[int]struct{}) // 记录已生成的数字
    rng := rand.New(rand.NewSource(time.Now().UnixNano()))
    for len(result) < n {
        num := min + rng.Intn(max-min)
        if _, exists := seen[num]; exists {
            continue // 重复则跳过
        }
        seen[num] = struct{}{}
        result = append(result, num)
    }
    return result
}

// 获取资讯列表
func (h *NewsHandlerOld) GetNews(ctx *server.Context) (interface{}, error) {
    var (
        pageIndex = 1
        pageSize  = 30
        conds     = []string{
            "n.status = 2",
            "n.deleted = 0",
        }
    )
    if ctx.Args.Has("page_index") && ctx.Args.Get("page_index") != "" {
        pageIndex = convert.Atoi(ctx.Args.Get("page_index"))
    }
    if ctx.Args.Has("page_size") && ctx.Args.Get("page_size") != "" {
        pageSize = convert.Atoi(ctx.Args.Get("page_size"))
    }
    if ctx.Args.Has("source_id") && ctx.Args.Get("source_id") != "" {
        conds = append(conds, fmt.Sprintf("n.source_id = %s", ctx.Args.Get("source_id")))
    }
    count := 0
    db.DB().QueryRow(fmt.Sprintf("SELECT COUNT(*) as count FROM `news` as n INNER JOIN `news_source` as s ON n.source_id = s.id AND s.status = 1 WHERE %v", strings.Join(conds, " AND "))).Scan(&count)
    var (
        querySQL = fmt.Sprintf("SELECT "+formatStruct.ParseStructFields(&model.NewsData{}, "n.content").ColsToString()+
            " FROM news as n INNER JOIN news_source as s ON n.source_id = s.id AND s.status = 1 "+
            "WHERE %v  ORDER BY n.published DESC LIMIT ? OFFSET ?", strings.Join(conds, " AND "))
    )
    row, err := db.DB().Query(querySQL, pageSize, (pageIndex-1)*pageSize)
    if err != nil {
        log.Err(fmt.Sprintf("GetNews %+v %+v", querySQL, err))
        return nil, errors.New(errorMsg.DataError)
    }
    defer row.Close()
    list := []*model.NewsData{}
    desLen := 300
    for row.Next() {
        info := &model.NewsData{}
        if err := row.Scan(formatStruct.ParseStructFields(info, "n.content").GetPtrs()...); err != nil {
            log.Err(fmt.Sprintf("%v  %+v", querySQL, err))
            continue
        }
        info.Views, _ = cache.GetNewsViewsCache(info.Id)
        info.Link = fmt.Sprintf("%s%s%d", newsDomain, "/detail?id=", info.Id)
        // 截取简介
        runes := []rune(info.Description)
        info.Description = string(runes)
        if len(runes) > desLen {
            info.Description = string(runes[:desLen])
        }
        list = append(list, info)
    }
    return map[string]interface{}{
        "list":  list,
        "total": count,
    }, nil
}

// 获取资讯详情
func (h *NewsHandlerOld) GetNewsInfo(ctx *server.Context) (interface{}, error) {
    if !ctx.Args.Has("id") || ctx.Args.Get("id") == "" {
        return nil, errors.New(errorMsg.ParamError)
    }
    info := &model.NewsData{}
    querySql := "SELECT " + formatStruct.ParseStructFields(&model.NewsData{}).ColsToString() + " FROM `news` as n WHERE n.id = ?"
    row := db.DB().QueryRow(querySql, ctx.Args.Get("id"))
    err := row.Scan(formatStruct.ParseStructFields(info).GetPtrs()...)
    if err != nil {
        log.Err(fmt.Sprintf("GetNewsInfo %v  %v %+v", querySql, ctx.Args.Get("id"), err))
        return nil, errors.New(errorMsg.DataError)
    }
    //访问量加1
    err = cache.SaveNewsViewCache(info.Id)
    if err != nil {
        log.Err(fmt.Sprintf("NewsViewCacheData  %v  %+v", ctx.Args.Get("id"), err))
    }
    info.Views, _ = cache.GetNewsViewsCache(info.Id)
    info.Link = fmt.Sprintf("%s%s%d", newsDomain, "/detail?id=", info.Id)
    return map[string]interface{}{
        "info": info,
    }, nil
}

// 获取资讯分类
func (h *NewsHandlerOld) GetNewsCate(ctx *server.Context) (interface{}, error) {
    var (
        lang  = "en"
        conds = []string{
            "status = 1",
            "deleted = 0",
        }
    )
    if ctx.Args.Has("lang") && ctx.Args.Get("lang") != "" {
        lang = ctx.Args.Get("lang")
    }
    langId, _ := cache.GetLang(lang)
    conds = append(conds, fmt.Sprintf("lang = %d", langId))
    var (
        querySQL = fmt.Sprintf("SELECT "+formatStruct.ParseStructFields(&model.NewsSource{}).ColsToString()+
            " FROM news_source "+
            "WHERE %v order by sort asc", strings.Join(conds, " AND "))
    )
    row, err := db.DB().Query(querySQL)
    if err != nil {
        log.Err(fmt.Sprintf("GetNewsCate %+v %+v", querySQL, err))
        return nil, errors.New(errorMsg.DataError)
    }
    defer row.Close()
    list := []*model.NewsSource{}
    for row.Next() {
        info := &model.NewsSource{}
        if err := row.Scan(formatStruct.ParseStructFields(info).GetPtrs()...); err != nil {
            log.Err(fmt.Sprintf("%v  %+v", querySQL, err))
            continue
        }
        list = append(list, info)
    }
    return map[string]interface{}{
        "list": list,
    }, nil
}

type NewsHandler struct {
}

// 获取精选资讯V1
func (h *NewsHandler) GetChoiceNews(ctx *server.Context) (interface{}, error) {
    var (
        limit           int
        querySQL        string
        queryfiledValue []interface{}
        ret             []interface{}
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
    if n := ctx.Args.Get("num"); n == "" {
        limit = 5
    } else {
        limit, err = strconv.Atoi(n)
        if err != nil {
            return err.Error(), nil
        }
    }
    // 传入参数
    filedKeys, filedValue := parseUrlData([]string{"module", "channel", "region", "lang"},
        []string{"mtd.module_id", "cl.channel_id", "cla.country_code", "cla.lang_code"}, ctx.Args)

    // 查看缓存
    key := fmt.Sprintf("%v-%v-%v-%v", filedValue[0], filedValue[1], filedValue[2], filedValue[3])
    list := cache.GetChoiceNewsCache(key)

    // 默认参数
    defaultFiledKeys := []string{"mt.status", "mt.deleted", "cl.status", "cla.deleted"}
    defaultFiledValue := []interface{}{1, 0, 1, 0}
    filedKeys = append(filedKeys, defaultFiledKeys...)
    filedValue = append(filedValue, defaultFiledValue...)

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
            querySQL = "SELECT " + formatStruct.ParseStructFields(&model.NewsTData{}, "n.content").ColsToString() +
                " FROM module_template_detail mtd JOIN module_template mt ON mtd.template_id=mt.id AND mtd.record_id<>-1 " +
                "JOIN country_language cla ON mt.country_lang_id=cla.id JOIN news_source ns ON ns.id = mtd.record_id AND ns.status = 1 " +
                "JOIN news n ON n.source_id=ns.id WHERE mt.status=1 AND mt.deleted=0 AND mtd.module_id=? AND cla.lang_code=? AND " +
                "mt.is_default=1 ORDER BY n.published DESC,mtd.weight DESC LIMIT 50;"
        } else {
            queryfiledValue = append(queryfiledValue, filedValue...)
            querySQL = "SELECT " + formatStruct.ParseStructFields(&model.NewsTData{}, "n.content").ColsToString() +
                " FROM module_template_detail mtd JOIN module_template mt ON mtd.template_id=mt.id AND mtd.record_id<>-1 " +
                "JOIN channel_list cl ON mt.channel_id=cl.id JOIN country_language cla ON mt.country_lang_id=cla.id " +
                "JOIN news_source ns ON ns.id = mtd.record_id AND ns.status = 1 JOIN news n ON n.source_id=ns.id " +
                where + " ORDER BY mtd.weight DESC LIMIT 50;"
        }

        rows, err := db.DB().Query(querySQL, queryfiledValue...)
        if err != nil {
            log.Err(fmt.Sprintf("%v %+v", ctx.Args.Get("_ip"), err))
            return nil, err
        }
        defer rows.Close()
        for rows.Next() {
            info := &model.NewsTData{}
            if err := rows.Scan(formatStruct.ParseStructFields(info, "n.content").GetPtrs()...); err != nil {
                log.Err(err)
                continue
            }
            info.Link = fmt.Sprintf("%s%s%d", newsDomain, "/detail?id=", info.Id)
            // 截取简介
            desLen := 300
            runes := []rune(info.Description)
            info.Description = string(runes)
            if len(runes) > desLen {
                info.Description = string(runes[:desLen])
            }
            list = append(list, info)
        }
        if len(list) == 0 {
            return list, nil
        }
        // 写入缓存
        cache.SetChoiceNewsCache(key, list)
    }
    if limit >= len(list) {
        return map[string]interface{}{
            "list": list,
        }, nil
    }
    randArr := randomNumbers(0, len(list)-1, limit)
    for _, i := range randArr {
        item := list[i]
        item.Views, _ = cache.GetNewsViewsCache(item.Id)
        ret = append(ret, item)
    }
    return map[string]interface{}{
        "list": ret,
    }, nil
}

// 获取资讯分类V1
func (h *NewsHandler) GetNewsCate(ctx *server.Context) (interface{}, error) {
    var (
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
    list := cache.GetNewsCateCache(key)

    // 默认参数
    filedKeys = append(filedKeys, "mt.status", "mt.deleted", "cl.status", "cla.deleted")
    filedValue = append(filedValue, 1, 0, 1, 0)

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
            querySQL = "SELECT " + formatStruct.ParseStructFields(&model.NewsSourceTData{}, "n.content").ColsToString() +
                " FROM module_template_detail mtd JOIN module_template mt ON mtd.template_id=mt.id AND mtd.record_id<>-1 " +
                "JOIN country_language cla ON mt.country_lang_id=cla.id JOIN news_source ns ON ns.id = mtd.record_id AND ns.status = 1 " +
                "WHERE mt.status=1 AND mt.deleted=0 AND mtd.module_id=? AND cla.lang_code=? AND mt.is_default=1 ORDER BY mtd.weight DESC;"
        } else {
            queryfiledValue = append(queryfiledValue, filedValue...)
            querySQL = "SELECT " + formatStruct.ParseStructFields(&model.NewsSourceTData{}, "n.content").ColsToString() +
                " FROM module_template_detail mtd JOIN module_template mt ON mtd.template_id=mt.id AND mtd.record_id<>-1 " +
                "JOIN channel_list cl ON mt.channel_id=cl.id JOIN country_language cla ON mt.country_lang_id=cla.id " +
                "JOIN news_source ns ON ns.id = mtd.record_id AND ns.status = 1 " + where + " ORDER BY mtd.weight DESC;"
        }

        rows, err := db.DB().Query(querySQL, queryfiledValue...)
        if err != nil {
            log.Err(fmt.Sprintf("%v %+v", ctx.Args.Get("_ip"), err))
            return nil, err
        }
        defer rows.Close()
        for rows.Next() {
            info := &model.NewsSourceTData{}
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
        cache.SetNewsCateCache(key, list)
    }
    return map[string]interface{}{
        "list": list,
    }, nil
}
