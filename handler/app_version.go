package handler

import (
    "errors"
    "go.manyji.com/lib/formatStruct"
    "go.manyji.com/lib/log"
    "minus_screen_api/cache"
    "minus_screen_api/internal/common"
    "minus_screen_api/internal/db"
    "minus_screen_api/internal/model"
    "minus_screen_api/internal/server"
    "strings"
    "time"
)

type AppVersionHandler struct {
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
        var queryCountSQL = "SELECT " + formatStruct.ParseStructFields(&model.AppVersionInfo{}).ColsToString() +
            " FROM app_version av JOIN channel_list cl ON cl.id=av.channel_id WHERE av.status=1 AND cl.channel_id=? ORDER BY av.publish_time DESC LIMIT 1;"
        err = db.DB().QueryRow(queryCountSQL, channel).Scan(formatStruct.ParseStructFields(&appVersion).GetPtrs()...)
        if err != nil {
            log.Err(err)
            return nil, errors.New("版本查询失败")
        }
        cache.SetAppVersionInfoCache(channel, appVersion)
    }

    if version == appVersion.Version || appVersion.PushTimeRange == "" {
        return nil, errors.New("没有最新版本")
    }

    pushTimes := strings.Split(appVersion.PushTimeRange, " - ")
    ok, err := inRange(localTimeStr, pushTimes[0], pushTimes[1])
    if !ok || err != nil {
        return nil, errors.New("不在推送时间范围")
    }

    ret := &model.AppVersionInfoRet{
        Version:     appVersion.Version,
        Channel:     appVersion.Channel,
        FileUrl:     CDNURL + appVersion.FileUrl,
        FileMd5:     appVersion.FileMd5,
        Size:        appVersion.Size,
        PublishTime: appVersion.PublishTime,
    }

    return ret, nil
}

func inRange(target, start, end string) (bool, error) {
    // 指定时间格式
    layout := "15:04:05"

    // 解析成 time.Time
    t, err := time.Parse(layout, target)
    if err != nil {
        return false, err
    }
    s, err := time.Parse(layout, start)
    if err != nil {
        return false, err
    }
    e, err := time.Parse(layout, end)
    if err != nil {
        return false, err
    }

    // 判断是否在区间内
    return (t.Equal(s) || t.After(s)) && (t.Before(e) || t.Equal(e)), nil
}
