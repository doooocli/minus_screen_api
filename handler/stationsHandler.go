package handler

import (
    "bytes"
    "errors"
    "fmt"
    "go.manyji.com/lib/formatStruct"
    "go.manyji.com/lib/json"
    "go.manyji.com/lib/log"
    "io"
    "minus_screen_api/cache"
    "minus_screen_api/internal/common"
    "minus_screen_api/internal/db"
    "minus_screen_api/internal/model"
    "minus_screen_api/internal/server"
    "net/http"
    "net/url"
    "strings"
    "time"
)

const (
    SearchStationURI = "/json/stations/search" // 电台高级搜索
    CheckURI         = "/json/checks"          // 电台站点在线检查
    SearchByUuidURI  = "/json/stations/byuuid" // 通过uuid搜索
)

type StationsHandler struct{}

func (m *StationsHandler) GetRegionStations(ctx *server.Context) (interface{}, error) {
    req := []common.CheckArgMap{
        {Key: "region", Msg: "缺少国家地区参数"},
        // {Key: "module", Msg: "缺少模块ID"},
    }

    if err := common.CheckArgRequired(ctx.Args, req...); err != nil {
        return nil, err
    }

    // mid := ctx.Args.Get("module")
    region := ctx.Args.Get("region")
    limit := ctx.Args.Get("limit")
    if limit == "" {
        limit = "100"
    }
    offset := ctx.Args.Get("offset")
    if offset == "" {
        offset = "0"
    }
    list, err := getRegionStationList(region, limit, offset)
    if err != nil {
        return nil, errors.New("没有更多的电台了")
    }
    // index := common.GetRandNum(len(list))
    // 检测电台站点是否在线
    //for index := len(list) - 1; index >= 0; index-- {
    //	uuid := list[index].StationUUID
    //	checksList := FetchChecks(mid, uuid)
    //	if checksList == nil || len(checksList) == 0 {
    //		log.Err(uuid, errors.New("该电台没有可用的信号源！"))
    //		continue
    //	}
    //	for _, check := range checksList {
    //		if check.OK == 1 {
    //			flag = true
    //			station = list[index]
    //			break
    //		}
    //	}
    //	if flag {
    //		break
    //	}
    //}

    return list, nil
}

func getRegionStationList(region, limit, offset string) ([]*model.StationData, error) {
    var (
        // station *model.StationData
        list []*model.StationData
    )
    var querySQL = "SELECT " + formatStruct.ParseStructFields(&model.StationData{}).ColsToString() +
        " FROM stations_resource sr WHERE sr.country_code=? ORDER BY votes DESC LIMIT ? OFFSET ?;"
    rows, err := db.DB().Query(querySQL, region, limit, offset)
    if err != nil {
        log.Err(err)
        return nil, err
    }
    defer rows.Close()
    for rows.Next() {
        info := &model.StationData{}
        if err = rows.Scan(formatStruct.ParseStructFields(info).GetPtrs()...); err != nil {
            log.Err(err)
            return nil, err
        }
        list = append(list, info)
    }
    return list, nil
}

func (m *StationsHandler) Search(ctx *server.Context) (interface{}, error) {
    var (
        list       []*model.StationData
        where      string
        filedValue []interface{}
    )

    keyword := ctx.Args.Get("keyword")
    if keyword != "" {
        where = "WHERE name LIKE ? OR state LIKE ? OR country LIKE ? OR language LIKE ? "
        filedValue = append(filedValue, "%"+keyword+"%", "%"+keyword+"%", "%"+keyword+"%", "%"+keyword+"%")
    }
    limit := ctx.Args.Get("limit")
    if limit == "" {
        limit = "100"
    }
    offset := ctx.Args.Get("offset")
    if offset == "" {
        offset = "0"
    }

    var querySQL = "SELECT " + formatStruct.ParseStructFields(&model.StationData{}).ColsToString() +
        " FROM stations_resource " + where + "ORDER BY votes DESC LIMIT ? OFFSET ?;"
    rows, err := db.DB().Query(querySQL, append(filedValue, limit, offset)...)
    if err != nil {
        log.Err(err)
        return nil, err
    }
    defer rows.Close()
    for rows.Next() {
        info := &model.StationData{}
        if err = rows.Scan(formatStruct.ParseStructFields(info).GetPtrs()...); err != nil {
            log.Err(err)
            return nil, err
        }
        list = append(list, info)
    }
    return list, nil
}

func (m *StationsHandler) GetCountries(ctx *server.Context) (interface{}, error) {
    var (
        list []*model.StationCountry
    )

    limit := ctx.Args.Get("limit")
    if limit == "" {
        limit = "100"
    }
    offset := ctx.Args.Get("offset")
    if offset == "" {
        offset = "0"
    }

    querySQL := "SELECT " + formatStruct.ParseStructFields(&model.StationCountry{}).ColsToString() +
        " FROM stations_resource GROUP BY country,country_code ORDER BY country LIMIT ? OFFSET ?;"
    rows, err := db.DB().Query(querySQL, limit, offset)
    if err != nil {
        log.Err(err)
        return nil, err
    }
    defer rows.Close()
    for rows.Next() {
        info := &model.StationCountry{}
        if err = rows.Scan(formatStruct.ParseStructFields(info).GetPtrs()...); err != nil {
            log.Err(err)
            return nil, err
        }
        list = append(list, info)
    }
    return list, nil
}

func (m *StationsHandler) GetStation(ctx *server.Context) (interface{}, error) {
    var (
        station model.StationData
    )

    req := []common.CheckArgMap{
        {Key: "station_uuid", Msg: "缺少电台uuid参数"},
    }
    err := common.CheckArgRequired(ctx.Args, req...)
    if err != nil {
        return nil, err
    }
    uuid := ctx.Args.Get("station_uuid")
    querySQL := "SELECT " + formatStruct.ParseStructFields(&model.StationData{}).ColsToString() +
        " FROM stations_resource WHERE station_uuid=? limit 1;"
    err = db.DB().QueryRow(querySQL, uuid).Scan(formatStruct.ParseStructFields(&station).GetPtrs()...)
    if err != nil {
        log.Err(err)
        return nil, err
    }

    return station, nil
}

func (m *StationsHandler) GetStationList(ctx *server.Context) (interface{}, error) {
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
    // 分页参数
    limit := ctx.Args.Get("limit")
    if limit == "" {
        limit = "100"
    }
    offset := ctx.Args.Get("offset")
    if offset == "" {
        offset = "0"
    }
    // 传入参数
    filedKeys, filedValue := parseUrlData([]string{"module", "channel", "region", "lang"},
        []string{"mtd.module_id", "cl.channel_id", "cla.country_code", "cla.lang_code"}, ctx.Args)

    // 查看缓存
    key := fmt.Sprintf("%v-%v-%v-%v", filedValue[0], filedValue[1], filedValue[2], filedValue[3])
    list := cache.GetStationListCache(key)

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
            querySQL = "SELECT " + formatStruct.ParseStructFields(&model.StationTData{}).ColsToString() +
                " FROM module_template_detail mtd JOIN module_template mt ON mtd.template_id=mt.id AND mtd.record_id<>-1 " +
                "JOIN country_language cla ON mt.country_lang_id=cla.id JOIN stations_resource sr ON mtd.record_id=sr.id " +
                "WHERE mt.status=1 AND mt.deleted=0 AND mtd.module_id=? AND cla.lang_code=? AND mt.is_default=1 " +
                "ORDER BY mtd.weight DESC,sr.votes DESC LIMIT ? OFFSET ?;"
        } else {
            queryfiledValue = append(queryfiledValue, filedValue...)
            querySQL = "SELECT " + formatStruct.ParseStructFields(&model.StationTData{}).ColsToString() +
                " FROM module_template_detail mtd JOIN module_template mt ON mtd.template_id=mt.id AND mtd.record_id<>-1 " +
                "JOIN channel_list cl ON mt.channel_id=cl.id JOIN country_language cla ON mt.country_lang_id=cla.id " +
                "JOIN stations_resource sr ON mtd.record_id=sr.id " + where + " ORDER BY mtd.weight DESC,sr.votes DESC LIMIT ? OFFSET ?;"
        }

        rows, err := db.DB().Query(querySQL, append(queryfiledValue, limit, offset)...)
        if err != nil {
            log.Err(fmt.Sprintf("%v %+v", ctx.Args.Get("_ip"), err))
            return nil, err
        }
        defer rows.Close()
        var rank int64
        for rows.Next() {
            rank++
            info := &model.StationTData{}
            if err = rows.Scan(formatStruct.ParseStructFields(info).GetPtrs()...); err != nil {
                log.Err(err)
                return nil, err
            }
            list = append(list, info)
        }
        // 写入缓存
        cache.SetStationListCache(key, list)
    }

    return list, nil
}

func FetchStations(moduleId string, name string, countryCode string, language string) []*model.Station {
    var stations []*model.Station
    q := url.Values{}
    if name != "" {
        q.Set("name", name)
    }
    if countryCode != "" {
        q.Set("countrycode", countryCode)
    }
    if language != "" {
        q.Set("language", language)
    }
    q.Set("codec", "MP3")
    q.Set("order", "votes") // 排序
    res, err := doRequest(GenerateURL(moduleId, SearchStationURI, ""), "", q)
    if err != nil {
        log.Err("FetchStations doRequest:", err.Error())
        return nil
    }
    defer res.Body.Close()
    info, _ := io.ReadAll(res.Body)
    if res.StatusCode != 200 {
        log.Err("FetchStations res fail:", res.StatusCode, string(info))
        return nil
    }
    if err := json.Unmarshal(info, &stations); err != nil {
        // log.Debug(string(info))
        fmt.Println("Unmarshal fail:", string(info))
        log.Err("FetchStations Unmarshal", err.Error())
        return nil
    }
    return stations
}

func FetchStationsByUuid(moduleId string, uuid string) *model.Station {
    var stations []*model.Station
    q := url.Values{}
    q.Set("uuids", uuid)
    res, err := doRequest(GenerateURL(moduleId, SearchByUuidURI, ""), "", q)
    if err != nil {
        log.Err("FetchStationsByUuid doRequest:", err.Error())
        return nil
    }
    defer res.Body.Close()
    info, _ := io.ReadAll(res.Body)
    if res.StatusCode != 200 {
        log.Err("FetchStationsByUuid res fail:", res.StatusCode, string(info))
        return nil
    }
    if err := json.Unmarshal(info, &stations); err != nil {
        // log.Debug(string(info))
        // fmt.Println("Unmarshal fail:", string(info))
        log.Err("FetchStationsByUuid Unmarshal", err.Error())
        return nil
    }
    if len(stations) < 1 {
        log.Err(errors.New("FetchStationsByUuid stations is empty"))
        return nil
    }
    return stations[0]
}

func GenerateURL(moduleId string, uri string, term string) string {
    s := GetModuleConfigHtmlUrl(moduleId)
    return s + uri + term
}

func FetchChecks(moduleId string, UUID string) []*model.Check {
    var checks []*model.Check
    res, err := doRequest(GenerateURL(moduleId, CheckURI, "/"+UUID), "", nil)
    if err != nil {
        log.Err("FetchChecks doRequest:", err.Error())
        return nil
    }
    defer res.Body.Close()
    info, _ := io.ReadAll(res.Body)
    if res.StatusCode != 200 {
        log.Err("FetchChecks res fail:", res.StatusCode, string(info))
        return nil
    }
    if err := json.Unmarshal(info, &checks); err != nil {
        log.Err("FetchChecks Unmarshal", err.Error())
        return nil
    }
    return checks
}

func (m *StationsHandler) StationCheck(ctx *server.Context) (interface{}, error) {
    var (
        //status int
        //msg    string
        resp = make(map[string]interface{})
    )
    reqArg := []common.CheckArgMap{
        {Key: "station_uuid", Msg: "缺少电台url参数"},
    }
    err := common.CheckArgRequired(ctx.Args, reqArg...)
    if err != nil {
        resp["status"] = -1
        resp["msg"] = err.Error()
        return resp, nil
    }
    stationUuid := ctx.Args.Get("station_uuid")
    streamURL := getStationUrl(stationUuid)
    if streamURL == "" {
        resp["status"] = -1
        resp["msg"] = "无电台url"
        return resp, nil
    }

    client := &http.Client{
        Timeout: 5 * time.Second,
    }

    req, err := http.NewRequest(http.MethodGet, streamURL, nil)
    if err != nil {
        resp["status"] = -1
        resp["msg"] = err.Error()
        return resp, nil
    }

    // 防止被部分服务器拒绝
    req.Header.Set("User-Agent", "RadioBrowser-Go-Client/1.0")
    req.Header.Set("Icy-MetaData", "1")

    res, err := client.Do(req)
    if err != nil {
        resp["status"] = -1
        resp["msg"] = err.Error()
        return resp, nil
    }
    defer res.Body.Close()

    if res.StatusCode != http.StatusOK {
        resp["status"] = -1
        resp["msg"] = err
        return resp, nil
    }

    ct := strings.ToLower(res.Header.Get("Content-Type"))
    if !strings.Contains(ct, "audio") &&
        !strings.Contains(ct, "application/octet-stream") {
        resp["status"] = -1
        resp["msg"] = err
        return resp, nil
    }

    // 关键：读取少量字节
    buf := make([]byte, 4096)
    n, err := res.Body.Read(buf)

    if n <= 0 || err != nil {
        resp["status"] = -1
        resp["msg"] = err
        return resp, nil
    }

    // 简单排除 HTML / JSON
    if bytes.Contains(bytes.ToLower(buf[:n]), []byte("<html")) {
        resp["status"] = -1
        resp["msg"] = err
        return resp, nil
    }

    resp["status"] = 0
    resp["msg"] = "Url正常"
    return resp, err
}

func getStationUrl(stationUuid string) string {
    var stationUrl string
    querySQL := `SELECT url FROM stations_resource WHERE station_uuid=?;`
    _ = db.DB().QueryRow(querySQL, stationUuid).Scan(&stationUrl)

    return stationUrl
}

func getLanguage(langShort string) string {
    var language string
    querySQL := `SELECT name_en FROM lang WHERE short=?;`
    _ = db.DB().QueryRow(querySQL, langShort).Scan(&language)
    if language == "" {
        language = "english"
    }
    return language
}
