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
	if err := json.Unmarshal([]byte(t.Data), &item); err != nil {
		log.Err(err)
	}
	//解析地区信息
	if err := json.Unmarshal([]byte(item.UserRegion), &item); err != nil {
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
	data.Set("country_code", item.CountryCode)
	data.Set("user_country", item.UserCountry)
	data.Set("user_province", item.UserProvince)
	data.Set("user_city", item.UserCity)
	data.Set("user_area", item.UserArea)
	data.Set("uuid", item.Uuid)
	data.Set("google_adid", item.GoogleAdid)
	data.Set("app_version_code", item.AppVersionCode)
	data.Set("app_version_name", item.AppVersionName)
	data.Set("package_name", item.PackageName)
	data.Set("ch", item.Ch)
	data.Set("zch", item.ZCh)
	data.Set("dev_cpu", item.DeviceCpuInfo)
	data.Set("dev_mem", item.DeviceMemInfo)
	data.Set("sys_lang", item.SysLanguage)
	data.Set("net_type", item.NetworkType)
	data.Set("ip", item.IP)
	data.Set("oaid", item.Oaid)
	data.Set("imei", item.Imei)
	data.Set("imsi", item.Imsi)
	data.Set("last_start_time", strconv.FormatInt(t.Time, 10))

	//港澳台地区特殊处理
	if item.UserProvince == "台湾省" || item.UserProvince == "香港特别行政区" || item.UserProvince == "澳门特别行政区" {
		data.Set("country_region", item.UserProvince)
	} else {
		data.Set("country_region", item.UserCountry)
	}

	parseData := formatStruct.ParseStructFields(&model.DeviceInfo{}, "id")
	sql, values := parseData.FormatAddSql("report_devices", data)
	//println(sql)
	if _, err := db.DB().Exec(sql, values...); err != nil {
		log.Err(err)
	}
	//fmt.Println(data)
}
