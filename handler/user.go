package handler

import (
	"encoding/json"
	"fmt"
	"minus_screen_report/internal/common"
	"minus_screen_report/internal/db"
	"minus_screen_report/internal/model"
	"minus_screen_report/internal/mq"
	"minus_screen_report/pkg/lib/formatStruct"
	"minus_screen_report/pkg/lib/hash"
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

	t := time.Unix(reMod.Start, 0)
	dateSrt := t.Format("2006-01-02")
	cacheKey := fmt.Sprintf("%s_%s", UserReportLogCache, dateSrt)
	//查询今天是否已计算过
	isset, _ := db.SysRedis().Set(cacheKey).SIsMember(reMod.DeviceId).Bool()
	//已经有记录了
	if isset {
		return
	}
	//加入已有记录
	db.SysRedis().Set(cacheKey).SAdd(reMod.DeviceId).Error()
	err = db.SysRedis().Key(cacheKey).Expire(24 * 3600).Error()

	querySql := "SELECT " + formatStruct.ParseStructFields(&model.RetentionUser{}).ColsToString() + " FROM `report_devices`  WHERE dev_id = ?"
	user := &model.RetentionUser{}
	db.DB().QueryRow(querySql, reMod.DeviceId).Scan(formatStruct.ParseStructFields(user).GetPtrs()...)
	user.ReportTime = reMod.Start

	//新增日留存
	handRegisterDay(user)
	////新增周留存
	handRegisterWeek(user)
	////新增月留存
	handRegisterMonth(user)

}

// 处理新增日留存
func handRegisterDay(user *model.RetentionUser) {
	diffDay := common.DaysDiff(user.RepTime, user.ReportTime)
	if diffDay < 1 {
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
	t := time.Unix(user.RepTime, 0).Local()
	dateStr := t.Format("2006-01-02")
	sql := "UPDATE retention_register_day  SET " + column + "  =  " + column + " + 1  WHERE date = ? and version = ? and channel = ?"
	_, err := db.DB().Exec(sql, dateStr, user.Version, user.Channel)
	if err != nil {
		log.Err(fmt.Printf("更新新增用户日留存失败: %s", err.Error()))
	}
}

// 处理新增周留存
func handRegisterWeek(user *model.RetentionUser) {
	diffWeek := common.WeeksDiff(user.RepTime, user.ReportTime)
	if diffWeek < 1 {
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
	start, _ := common.GetWeekRange(user.RepTime)
	startDate := start.Format("2006-01-02")
	sql := "UPDATE retention_register_week  SET " + column + "  =  " + column + " + 1  WHERE start = ? and version = ? and channel = ?"
	_, err := db.DB().Exec(sql, startDate, user.Version, user.Channel)
	if err != nil {
		log.Err(fmt.Printf("更新新增用户周留存失败: %s", err.Error()))
	}

}

// 处理新增月留存
func handRegisterMonth(user *model.RetentionUser) {
	diffMonth := common.MonthsDiff(user.RepTime, user.ReportTime)
	if diffMonth < 1 {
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
	start, _ := common.GetMonthRange(user.RepTime)
	startDate := start.Format("2006-01-02")
	sql := "UPDATE retention_register_month  SET " + column + "  =  " + column + " + 1  WHERE start = ? and version = ? and channel = ?"
	_, err := db.DB().Exec(sql, startDate, user.Version, user.Channel)
	if err != nil {
		log.Err(fmt.Printf("更新新增用户月留存失败: %s", err.Error()))
	}

}

// 创建标识
func createSign(date string, version string, channel string) string {
	str := fmt.Sprintf("%s/%s/%s", date, version, channel)
	return hash.MD5([]byte(str))
}
