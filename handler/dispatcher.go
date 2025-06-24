package handler

import (
	"encoding/json"
	"minus_screen_report/internal/db"
	"minus_screen_report/pkg/lib/log"
	"time"
)

var (
	//mq队列key
	ScreenReportApiMq = "screenReportApi"

	// 上报事件 action
	ModuleAction      = "ModuleReport"      //模块
	UserAction        = "UserReport"        //用户
	DeviceAction      = "DeviceReport"      //设备
	PerformanceAction = "PerformanceReport" //运行表现，系统性能
)

type ReportApiBaseData struct {
	Action   string `json:"action"`
	DeviceId string `json:"device_id"`
	Time     int64  `json:"time"`
	Data     string `json:"data"`
}

func SaveReportLog(t *ReportApiBaseData) {
	rawData, _ := json.Marshal(t)
	addSql := "INSERT INTO `report_log`(`event`,`raw_data`,`created_at`)VALUES(?,?,?)"
	if _, err := db.DB().Exec(addSql, t.Action, string(rawData), time.Now().Unix()); err != nil {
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
	}
}
