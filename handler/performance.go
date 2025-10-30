package handler

import (
    "go.manyji.com/lib/encoding/json"
    "minus_screen_report/internal/db"
    "minus_screen_report/internal/model"
    "minus_screen_report/pkg/lib/formatStruct"
    "minus_screen_report/pkg/lib/log"
    "net/url"
    "strconv"
)

// 系统性能 & 稳定性统计

func PerformanceReport(t *ReportApiBaseData) {
    item := model.ErrData{}
    data := url.Values{}
    err := json.Unmarshal([]byte(t.Data), &item)
    if err != nil {
        log.Err(err)
    }
    if len(item.ErrTime) > 10 {
        item.ErrTime = item.ErrTime[:10]
    }
    data.Set("dev_id", t.DeviceId)
    data.Set("rep_time", strconv.FormatInt(t.Time, 10))
    data.Set("err_time", item.ErrTime)
    data.Set("err_class", item.ErrClass)
    data.Set("err_method", item.ErrMethod)
    data.Set("err_line", item.ErrLine)
    data.Set("err_type", item.ErrType)
    data.Set("err_info", item.ErrInfo)

    parseData := formatStruct.ParseStructFields(&model.ErrData{}, "id")
    sql, values := parseData.FormatAddSql("report_client_error", data)
    //fmt.Println(item)
    _, err = db.DB().Exec(sql, values...)
    if err != nil {
        log.Err(err)
    }
}
