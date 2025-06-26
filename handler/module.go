package handler

import (
	"minus_screen_report/internal/db"
	"minus_screen_report/internal/server/com"
	"minus_screen_report/pkg/lib/json"
	"minus_screen_report/pkg/lib/log"
	"minus_screen_report/pkg/lib/util/convert"
	"time"
)

// 模块与内容交互统计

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
	if moduleId == 0 {
		log.Err("ModuleReportErr", "module_id=0")
		return
	}

	addSql := "INSERT INTO `user_module_report`(`data_time`,`device_id`,`module_id`,`app_id`,`click_num`,`req_num`,`created_at`)VALUES(?,?,?,?,?,?,?) " +
		"ON DUPLICATE KEY UPDATE `click_num`=`click_num`+VALUES(`click_num`),`req_num`=`req_num`+VALUES(`req_num`)"

	if _, err := db.DB().Exec(addSql, dataTime, info.DeviceId, moduleId, data["app_id"], clickNum, reqNum, createdAt); err != nil {
		log.Err("ModuleReportErr", err, addSql)
	}
}
