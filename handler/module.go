package handler

import (
	"minus_screen_report/internal/db"
	"minus_screen_report/internal/server/com"
	"minus_screen_report/pkg/lib/json"
	"minus_screen_report/pkg/lib/log"
	"minus_screen_report/pkg/lib/util/convert"
	"time"
)

// ModuleReport 模块与内容交互统计
func ModuleReport(info *ReportApiBaseData) {

	var (
		now = time.Now()
	)

	data := com.ReqArgs{}
	_ = json.Unmarshal([]byte(info.Data), &data)
	//log.Debug(data)
	moduleId := convert.Atoi(data["module_id"])
	clickNum := convert.Atoi(data["click_num"])
	reqNum := convert.Atoi(data["req_num"])
	createdAt := info.Time
	dataTime := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.Local).Unix()
	currentHour := time.Date(now.Year(), now.Month(), now.Day(), now.Hour(), 0, 0, 0, time.Local).Unix()
	if moduleId == 0 {
		log.Err("ModuleReportErr", "module_id=0")
		return
	}

	addSql := "INSERT INTO `user_module_report`(`data_time`,`hour_time`,`device_id`,`module_id`,`app_id`,`click_num`,`req_num`,`created_at`)VALUES(?,?,?,?,?,?,?,?) " +
		"ON DUPLICATE KEY UPDATE `click_num`=`click_num`+VALUES(`click_num`),`req_num`=`req_num`+VALUES(`req_num`)"

	if _, err := db.DB().Exec(addSql, dataTime, currentHour, info.DeviceId, moduleId, data["app_id"], clickNum, reqNum, createdAt); err != nil {
		log.Err("ModuleReportErr", err, addSql)
	}
}

// AppBehaviorReport 应用或小程序的安装卸载统计
func AppBehaviorReport(info *ReportApiBaseData) {

	var (
		now = time.Now()
	)

	data := com.ReqArgs{}
	_ = json.Unmarshal([]byte(info.Data), &data)
	createdAt := info.Time
	dataTime := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.Local).Unix()

	addSql := "INSERT INTO `app_behavior_report`(`data_time`,`package_name`,`app_type`,`behavior`,`created_at`)VALUES(?,?,?,?,?)"

	if _, err := db.DB().Exec(addSql, dataTime, data["package_name"], data["app_type"], data["behavior"], createdAt); err != nil {
		log.Err("AppBehaviorReportErr", err, addSql)
	}
}

// H5ModuleReport H5行为统计
func H5ModuleReport(info *ReportApiBaseData) {
	var (
		now = time.Now()
	)

	data := com.ReqArgs{}
	_ = json.Unmarshal([]byte(info.Data), &data)
	moduleId := convert.Atoi(data["module_id"])
	duration := convert.Atoi(data["duration"])
	reportTime := info.Time
	currentHour := time.Date(now.Year(), now.Month(), now.Day(), now.Hour(), 0, 0, 0, time.Local).Unix()
	if moduleId == 0 {
		log.Err("H5ModuleReportErr", "module_id=0")
		return
	}

	addSql := "INSERT INTO `h5_module_report`(`hour_time`,`device_id`,`module_id`,`duration`,`report_time`)VALUES(?,?,?,?,?) " +
		"ON DUPLICATE KEY UPDATE `duration`=`duration`+VALUES(`duration`)"

	if _, err := db.DB().Exec(addSql, currentHour, info.DeviceId, moduleId, duration, reportTime); err != nil {
		log.Err("H5ModuleReportErr", err, addSql)
	}
}
