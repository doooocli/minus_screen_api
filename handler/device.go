package handler

import (
	"go.manyji.com/lib/encoding/json"
	"go.manyji.com/lib/log"
	"minus_screen_report/internal/db"
	"minus_screen_report/internal/model"
	"minus_screen_report/pkg/lib/formatStruct"
	"net/url"
	"strconv"
)

// 机型与设备分布统计
func DeviceReport(t *ReportApiBaseData) {
	//fmt.Println("Hello!")
	item := model.DeviceInfoClient{}
	data := url.Values{}
	err := json.Unmarshal([]byte(t.Data), &item)
	//err := json.Unmarshal([]byte(t.Data), &data)
	if err != nil {
		log.Err(err)
	}

	data.Set("dev_id", item.DeviceId)
	data.Set("dev_brand", item.DeviceBrand)
	data.Set("dev_model", item.DeviceModel)
	data.Set("sys_version", item.SysVersion)
	data.Set("base_sys_version", item.BaseSysVersion)
	data.Set("dev_screen_size", item.DevScreenSize)
	data.Set("user_region", item.UserRegion)
	data.Set("rep_time", strconv.FormatInt(t.Time, 10))

	parseData := formatStruct.ParseStructFields(&model.DeviceInfo{}, "id")
	sql, values := parseData.FormatAddSql("report_devices", data)
	//println(sql)
	_, err = db.DB().Exec(sql, values...)
	if err != nil {
		log.Err(err)
	}
	//fmt.Println(data)
}
