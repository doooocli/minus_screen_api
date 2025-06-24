package handler

import (
	"encoding/json"
	"log"
	"minus_screen_report/internal/db"
	"minus_screen_report/internal/model"
	"minus_screen_report/pkg/lib/formatStruct"
	"minus_screen_report/pkg/lib/util/convert"
	"net/url"
	"strconv"
	"time"
)

// 用户行为统计
func UserReport(t *ReportApiBaseData) {
	data := map[string]string{}
	_ = json.Unmarshal([]byte(t.Data), &data)
	start := convert.Atoi(data["start_time"])
	end := convert.Atoi(data["end_time"])
	now := time.Now()
	date := now.Format("20060102")
	params := url.Values{}
	params.Set("device_id", t.DeviceId)
	params.Set("duration", strconv.Itoa(end-start))
	params.Set("date", date)
	params.Set("start_at", data["start_time"])
	params.Set("end_at", data["end_time"])
	params.Set("create_at", strconv.Itoa(int(t.Time)))
	parseData := formatStruct.ParseStructFields(&model.UserStatistics{}, "id")
	sql, values := parseData.FormatAddSql("activate_log", params)
	_, err := db.DB().Exec(sql, values...)
	if err != nil {
		log.Println("UserReport err:", err.Error())
	}

}
