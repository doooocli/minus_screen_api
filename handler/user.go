package handler

import (
	"encoding/json"
	"minus_screen_report/internal/db"
	"minus_screen_report/internal/model"
	"minus_screen_report/pkg/lib/formatStruct"
	"minus_screen_report/pkg/lib/log"
	"minus_screen_report/pkg/lib/util/convert"
	"time"
)

// 用户行为统计
func UserReport(t *ReportApiBaseData) {
	data := map[string]string{}
	_ = json.Unmarshal([]byte(t.Data), &data)
	timeList := []map[string]int64{}
	err := json.Unmarshal([]byte(data["time_list"]), &timeList)
	if err != nil {
		log.Err("UserReport err:", err.Error())
	}
	list := []*model.UserStatistics{}
	for _, item := range timeList {
		start := item["start"] / 1000
		end := item["end"] / 1000
		tSec := time.Unix(start, 0)
		date := tSec.Format("20060102")
		hour := tSec.Hour()
		params := &model.UserStatistics{
			DeviceId: t.DeviceId,
			Duration: int(end - start),
			Date:     convert.Atoi(date),
			Hour:     hour,
			StartAt:  start,
			EndAt:    end,
			CreateAt: t.Time,
		}
		list = append(list, params)
	}
	sql, batchVals, err := formatStruct.BatchFormatAddSql(list, "activate_log", "id")
	_, err = db.DB().Exec(sql, batchVals...)
	if err != nil {
		log.Err("UserReport 批量写入失败", sql, err)
	}

}
