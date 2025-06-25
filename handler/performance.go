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
    item := model.ErrInfoClient{}
    data := url.Values{}
    err := json.Unmarshal([]byte(t.Data), &item)
    if err != nil {
        log.Err(err)
    }

    data.Set("eid", item.EId)
    data.Set("dev_id", item.DeviceId)
    data.Set("err_type", item.ErrType)
    data.Set("err_info", item.ErrInfo)
    data.Set("data_time", item.DataTime)
    data.Set("rep_time", strconv.FormatInt(t.Time, 10))

    parseData := formatStruct.ParseStructFields(&model.ErrInfo{}, "id")
    sql, values := parseData.FormatAddSql("report_client_error", data)
    //println(sql)
    _, err = db.DB().Exec(sql, values...)
    if err != nil {
        log.Err(err)
    }
}
