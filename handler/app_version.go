package handler

import (
    "errors"
    "fmt"
    "go.manyji.com/lib/formatStruct"
    "go.manyji.com/lib/log"
    "minus_screen_api/cache"
    "minus_screen_api/internal/common"
    "minus_screen_api/internal/db"
    "minus_screen_api/internal/model"
    "minus_screen_api/internal/server"
    "strconv"
    "strings"
    "time"
)

type AppVersionHandler struct {
}

func (h *AppVersionHandler) CheckAppPatch(ctx *server.Context) (interface{}, error) {
    req := []common.CheckArgMap{
        //{Key: "device_id", Msg: "缺少设备ID参数"},
        //{Key: "device_model", Msg: "缺少设备型号参数"},
        //{Key: "country_code", Msg: "缺少国家区域参数"},
        {Key: "channel", Msg: "缺少渠道参数"},
        {Key: "version", Msg: "缺少版本参数"},
    }
    err := common.CheckArgRequired(ctx.Args, req...)
    if err != nil {
        return nil, err
    }
    deviceId := ctx.Args.Get("device_id")
    deviceModel := ctx.Args.Get("device_model")
    countryCode := ctx.Args.Get("country_code")
    channel := ctx.Args.Get("channel")
    version := ctx.Args.Get("version")

    //  获取任务配置
    task := cache.GetAppPatchTaskInfoCache(channel, version)
    if task == nil {
        return nil, errors.New("暂无补丁 -1")
    }

    if task.Status != 1 {
        return nil, errors.New("暂无补丁 -2")
    }

    // 获取补丁包缓存
    pkg := cache.GetAppPatchPkgInfoCache(task.PatchPkgId)
    if pkg == nil { // 缓存没有记录 从数据库获取

        dbPkg := &model.AppPatchPkg{}
        lock := db.SysRedis().Lock("setPkgCache").Lock(10) // 上锁
        if lock == nil {                                   // 获取锁失败
            return nil, errors.New("暂无补丁 0")
        }
        err = db.DB().QueryRow("SELECT "+formatStruct.ParseStructFields(&model.AppPatchPkg{}).ColsToString()+
            " FROM `app_patch_pkg` where id = ?", task.PatchPkgId).
            Scan(formatStruct.ParseStructFields(dbPkg).GetPtrs()...)
        if err != nil {
            log.Err(fmt.Sprintf("从数据库获取补丁包数据失败 %v | %d", err, task.PatchPkgId))
            lock.Unlock()
            return nil, errors.New("暂无补丁 -3")
        }

        cache.SetAppPatchPkgInfoCache(dbPkg)
        pkg = dbPkg
        lock.Unlock()
    }
    if pkg == nil {
        return nil, errors.New("暂无补丁 -4")
    }

    if pkg.Status != 1 {
        return nil, errors.New("暂无补丁 -5")
    }

    if pkg.Version != version || pkg.ChannelId != channel {
        return nil, errors.New("暂无补丁 -6")
    }

    // 非全量任务
    if task.Full != 1 {
        // 判断设备ID
        if !cache.AppPatchTaskFilterInfoCache(cache.PatchTaskFilterDevId, channel, version, deviceId) {
            return nil, errors.New("暂无补丁 -7")
        }

        // 判断设备型号
        if !cache.AppPatchTaskFilterInfoCache(cache.PatchTaskFilterDevModel, channel, version, deviceModel) {
            return nil, errors.New("暂无补丁 -8")
        }

        // 判断国家地区
        if !cache.AppPatchTaskFilterInfoCache(cache.PatchTaskFilterCountryCode, channel, version, countryCode) {
            return nil, errors.New("暂无补丁 -9")
        }
    }

    ret := &model.AppPatchPkgRet{
        Name:       pkg.Name,
        PatchCode:  pkg.PatchCode,
        ChannelId:  pkg.ChannelId,
        Version:    pkg.Version,
        FileUrl:    CDNURL + pkg.FileUrl,
        FileMd5:    pkg.FileMd5,
        Size:       pkg.Size,
        CreateTime: pkg.CreateTime,
    }
    return ret, nil
}

func (h *AppVersionHandler) CheckAppVersion(ctx *server.Context) (interface{}, error) {
    req := []common.CheckArgMap{
        //{Key: "device_id", Msg: "缺少设备ID参数"},
        {Key: "channel", Msg: "缺少渠道参数"},
        {Key: "version", Msg: "缺少版本参数"},
        {Key: "local_time", Msg: "缺少当地时间参数"},
    }
    err := common.CheckArgRequired(ctx.Args, req...)
    if err != nil {
        return nil, err
    }
    // 传入参数
    channel := ctx.Args.Get("channel")
    version := ctx.Args.Get("version")
    localTimeStr := ctx.Args.Get("local_time")
    // 查看缓存
    appVersion := cache.GetAppVersionInfoCache(channel)

    // 缓存没有记录
    if appVersion == (model.AppVersionInfo{}) {
        var querySQL = "SELECT " + formatStruct.ParseStructFields(&model.AppVersionInfo{}).ColsToString() +
            " FROM app_version_channel avc JOIN app_version av ON av.id=avc.version_id JOIN channel_list cl ON cl.id=avc.channel_id " +
            "WHERE av.status=1 AND cl.channel_id=? ORDER BY av.publish_time DESC LIMIT 1;"
        err = db.DB().QueryRow(querySQL, channel).Scan(formatStruct.ParseStructFields(&appVersion).GetPtrs()...)
        if err != nil {
            log.Err(err)
            return nil, errors.New("版本查询失败")
        }
        cache.SetAppVersionInfoCache(channel, appVersion)
    }

    if VersionCompare(version, appVersion.Version) >= 0 || appVersion.PushTimeRange == "" {
        return nil, errors.New("没有最新版本")
    }

    pushTimes := strings.Split(appVersion.PushTimeRange, " - ")
    ok, err := inRange(localTimeStr, pushTimes[0], pushTimes[1])
    if !ok || err != nil {
        return nil, errors.New("不在推送时间范围")
    }

    ret := &model.AppVersionInfoRet{
        Name:        appVersion.Name,
        Version:     appVersion.Version,
        Channel:     appVersion.Channel,
        FileUrl:     CDNURL + appVersion.FileUrl,
        FileMd5:     appVersion.FileMd5,
        Size:        appVersion.Size,
        PublishTime: appVersion.PublishTime,
        Features:    appVersion.Features,
    }

    return ret, nil
}

func inRange(target, start, end string) (bool, error) {
    // 指定时间格式
    layout := "15:04:05"

    // 解析成 time.Time
    t, err := time.Parse(layout, target)
    if err != nil {
        log.Err(target, err)
        return false, err
    }
    s, err := time.Parse(layout, start)
    if err != nil {
        log.Err(start, err)
        return false, err
    }
    e, err := time.Parse(layout, end)
    if err != nil {
        log.Err(end, err)
        return false, err
    }

    // 判断是否在区间内
    return (t.Equal(s) || t.After(s)) && (t.Before(e) || t.Equal(e)), nil
}

// 版本比较，-1|v1<v2, 0|v1=v2, 1|v1>v2
func VersionCompare(v1, v2 string) int {
    s1 := strings.Split(v1, ".")
    s2 := strings.Split(v2, ".")

    n := len(s1)
    if len(s2) > n {
        n = len(s2)
    }

    for i := 0; i < n; i++ {
        var x, y int

        if i < len(s1) {
            x, _ = strconv.Atoi(s1[i])
        }
        if i < len(s2) {
            y, _ = strconv.Atoi(s2[i])
        }

        if x > y {
            return 1
        }
        if x < y {
            return -1
        }
    }
    return 0
}
