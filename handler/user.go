package handler

import (
	"encoding/json"
	"fmt"
	"minus_screen_report/internal/common"
	"minus_screen_report/internal/db"
	"minus_screen_report/internal/model"
	"minus_screen_report/internal/mq"
	"minus_screen_report/pkg/lib/formatStruct"
	"minus_screen_report/pkg/lib/log"
	"minus_screen_report/pkg/lib/util/convert"
	"time"
)

var (
	UserReportLogCache = "UserReportLog"
)

// 用户行为统计
func UserReport(t *ReportApiBaseData) {
	data := map[string]interface{}{}
	_ = json.Unmarshal([]byte(t.Data), &data)
	timeList := []map[string]int64{}
	err := json.Unmarshal([]byte(data["time_list"].(string)), &timeList)
	if err != nil {
		log.Err("UserReport err:", err.Error())
	}
	list := []*model.UserStatistics{}
	start := int64(0)
	for _, item := range timeList {
		start = item["start"] / 1000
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
	reMod := &model.RetentionStatistics{
		DeviceId: t.DeviceId,
		Start:    start,
		Num:      len(list),
	}
	_json, _ := json.Marshal(reMod)
	redata := make(map[string]interface{})
	redata["data"] = string(_json)
	if err != nil {
		log.Err("UserReport 批量写入失败", sql, err)
	}

	//异步队列写进留存率计算队列
	go mq.SendMsg(RetentionMq, redata)

}

// 留存率统计
func Retention(redata map[string]interface{}) {
	reMod := &model.RetentionStatistics{}
	json.Unmarshal([]byte(redata["data"].(string)), reMod)
	//更新用户表数据
	sql := "UPDATE report_devices  SET start_num  =  start_num + ? , last_start_time = ? WHERE dev_id = ?"
	_, err := db.DB().Exec(sql, reMod.Num, reMod.Start, reMod.DeviceId)
	if err != nil {
		log.Err(fmt.Printf("更新用户打开次数失败: %s", err.Error()))
	}
	//查询是否已计算过
	isset, _ := db.SysRedis().Set(UserReportLogCache).SIsMember(reMod.DeviceId).Bool()
	//已经有记录了
	if isset {
		return
	}
	//加入已有记录
	db.SysRedis().Set(UserReportLogCache).SAdd(reMod.DeviceId).Error()
	loc := time.Now().Location()
	// 计算明天凌晨的时间
	year, month, day := time.Now().Date()
	midnight := time.Date(
		year, month, day, 0, 0, 0, 0, loc,
	).AddDate(0, 0, 1)
	timestamp := midnight.Unix()
	err = db.SysRedis().Key(UserReportLogCache).ExpireAt(int(timestamp)).Error()

	//计算新增每日留存
	//now := time.Now().Unix()
	now := reMod.Start

	//查询用户注册日期
	repTime := int64(0)
	querySql := "SELECT rep_time FROM `report_devices`  WHERE dev_id = ?"
	db.DB().QueryRow(querySql, reMod.DeviceId).Scan(&repTime)
	diffDay := common.DaysDiff(repTime, now)
	diffWeek := common.WeeksDiff(repTime, now)
	diffMonth := common.MonthsDiff(repTime, now)
	handRegisterDay(repTime, diffDay)
	handRegisterWeek(repTime, diffWeek)
	handRegisterMonth(repTime, diffMonth)

}

// 处理新增日留存
func handRegisterDay(repTime int64, diffDay int) {
	if diffDay == 0 {
		return
	}
	column := "d"
	switch {
	case diffDay < 7:
		column = fmt.Sprintf("%d%s", diffDay, column)
	case diffDay >= 7 && diffDay < 14:
		column = "7d"
	case diffDay >= 14 && diffDay < 30:
		column = "14d"
	case diffDay >= 30:
		column = "30d"
	default:
	}
	t := time.Unix(repTime, 0).Local()
	dateStr := t.Format("2006-01-02")
	sql := "UPDATE retention_register_day  SET " + column + "  =  " + column + " + 1  WHERE date = ?"
	_, err := db.DB().Exec(sql, dateStr)
	if err != nil {
		log.Err(fmt.Printf("更新新增用户日留存失败: %s", err.Error()))
	}
}

// 处理新增周留存
func handRegisterWeek(repTime int64, diffWeek int) {
	if diffWeek == 0 {
		return
	}
	column := "w"
	switch {
	case diffWeek < 9:
		column = fmt.Sprintf("%d%s", diffWeek, column)
	case diffWeek >= 9:
		column = "9w"
	default:
	}
	start, _ := common.GetWeekRange(repTime)
	startDate := start.Format("2006-01-02")
	sql := "UPDATE retention_register_week  SET " + column + "  =  " + column + " + 1  WHERE start = ?"
	_, err := db.DB().Exec(sql, startDate)
	if err != nil {
		log.Err(fmt.Printf("更新新增用户周留存失败: %s", err.Error()))
	}

}

// 处理新增月留存
func handRegisterMonth(repTime int64, diffMonth int) {
	if diffMonth == 0 {
		return
	}
	column := "m"
	switch {
	case diffMonth < 9:
		column = fmt.Sprintf("%d%s", diffMonth, column)
	case diffMonth >= 9:
		column = "9m"
	default:
	}
	start, _ := common.GetMonthRange(repTime)
	startDate := start.Format("2006-01-02")
	sql := "UPDATE retention_register_month  SET " + column + "  =  " + column + " + 1  WHERE start = ?"
	_, err := db.DB().Exec(sql, startDate)
	if err != nil {
		log.Err(fmt.Printf("更新新增用户月留存失败: %s", err.Error()))
	}

}
