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

// 机型与设备分布统计
func DeviceReport(t *ReportApiBaseData) {
	//fmt.Println("Hello!")
	item := model.DeviceInfo{}
	data := url.Values{}
	err := json.Unmarshal([]byte(t.Data), &item)
	//err := json.Unmarshal([]byte(t.Data), &data)
	if err != nil {
		log.Err(err)
	}

	data.Set("dev_id", t.DeviceId)
	data.Set("rep_time", strconv.FormatInt(t.Time, 10))
	data.Set("dev_brand", item.DeviceBrand)
	data.Set("dev_model", item.DeviceModel)
	data.Set("sys_version", item.SysVersion)
	data.Set("android_sys_version", item.AndroidSysVersion)
	data.Set("sdk_version", item.SDKVersion)
	data.Set("dev_screen_size", item.DevScreenSize)
	data.Set("user_region", item.UserRegion)
	data.Set("uuid", item.Uuid)
	data.Set("google_adid", item.GoogleAdid)
	data.Set("app_version_code", item.AppVersionCode)
	data.Set("app_version_name", item.AppVersionName)
	data.Set("package_name", item.PackageName)
	data.Set("ch", item.Ch)
	data.Set("zch", item.ZCh)
	data.Set("dev_cpu", item.DeviceCpuInfo)
	data.Set("dev_mem", item.DeviceMemInfo)

	parseData := formatStruct.ParseStructFields(&model.DeviceInfo{}, "id")
	sql, values := parseData.FormatAddSql("report_devices", data)
	//println(sql)
	_, err = db.DB().Exec(sql, values...)
	if err != nil {
		log.Err(err)
	}
	//fmt.Println(data)
}
