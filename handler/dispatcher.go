package handler

import (
	"encoding/json"
	"fmt"
	"minus_screen_report/internal/db"
	"minus_screen_report/pkg/lib/log"
	"time"
)

var (
	//mq队列key
	ScreenReportApiMq = "screenReportApi"
	RetentionMq       = "retention"

	// 上报事件 action
	ModuleAction      = "ModuleReport"      //模块
	UserAction        = "UserReport"        //用户
	DeviceAction      = "DeviceReport"      //设备
	PerformanceAction = "PerformanceReport" //运行表现，系统性能
	AppBehaviorAction = "AppBehaviorReport" //应用或小程序的安装卸载统计
	H5Action          = "H5ModuleReport"    // H5页面行为统计
)

type ReportApiBaseData struct {
	Action   string `json:"action"`
	DeviceId string `json:"device_id"`
	Time     int64  `json:"time"`
	Data     string `json:"data"`
}

func SaveReportLog(t *ReportApiBaseData) {
	var (
		now = time.Now()
	)

	tableName := now.Format("20060102")
	rawData, _ := json.Marshal(t)
	addSql := fmt.Sprintf("INSERT INTO `report_log_%v`(`event`,`raw_data`,`created_at`)VALUES(?,?,?)", tableName)
	if _, err := db.DB().Exec(addSql, t.Action, string(rawData), now.Unix()); err != nil {
		log.Err("SaveReportLogErr", err, addSql)
	}
}

func DoReportApiData(t *ReportApiBaseData) {
	switch t.Action {

	case ModuleAction: //模块与内容交互统计
		ModuleReport(t)
		break
	case UserAction: //用户行为统计
		UserReport(t)
		break
	case DeviceAction: //机型与设备分布统计
		DeviceReport(t)
		break
	case PerformanceAction: //系统性能 & 稳定性统计
		PerformanceReport(t)
		break
	case AppBehaviorAction: //应用或小程序的安装卸载统计
		AppBehaviorReport(t)
		break
	case H5Action: //应用或小程序的安装卸载统计
		H5ModuleReport(t)
		break
	}
}
