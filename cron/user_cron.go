package cron

import (
	"fmt"
	"minus_screen_report/internal/db"
	"minus_screen_report/internal/model"
	"minus_screen_report/pkg/lib/config"
	"minus_screen_report/pkg/lib/formatStruct"
	"minus_screen_report/pkg/lib/log"
	"minus_screen_report/pkg/lib/util/convert"
	"time"
)

//用户使用时长，启动次数

var (
	userCronInterval = *config.Int64("statistics.user_cron_interval", 3600, "时间间隔（秒）")
)

func UserBehaviorCron() {
	log.Debug("user behavior cron start......")

	//昨天
	go yesterdayLogData()

	//当天
	for {
		now := time.Now()
		doActivateLog(now, now)

		durationAndActive(now, now)

		time.Sleep(time.Second * time.Duration(userCronInterval))
	}

	log.Err("user behavior cron stop......")
}

// activate_log 数据整理到 user_startups_log
func doActivateLog(start, end time.Time) {
	logList := loadActivateLog(start, end)
	if len(logList) > 0 {
		saveStartupsLog(logList)
	}
}

// 1. 使用时长分布
func durationAndActive(start, end time.Time) {
	sqlStr := "INSERT INTO `use_duration_analysis` (" +
		" `data_time`,`channel`,`app_version`,`user_num`,`active_num`,`duration_3`,`duration_10`,`duration_30`,`duration_60`,`duration_180`,`duration_600`,`duration_1800`,`duration_1800_plus`" +
		")(SELECT t.`date` AS `dat_time`,IFNULL(t.`ch`,'') AS `channel`,IFNULL(t.`app_version`,'1.0')`app_version`,COUNT(DISTINCT t.device_id)`user_num`,COUNT(t.device_id)`active_num`," +
		"COUNT(CASE WHEN t.`duration`<3 THEN t.device_id END) AS `duration_3`," +
		"COUNT(CASE WHEN t.`duration`>=3 AND t.`duration`<11 THEN t.device_id END) AS `duration_10`," +
		"COUNT(CASE WHEN t.`duration`>=11 AND  t.`duration`<31 THEN t.device_id END) AS `duration_30`," +
		"COUNT(CASE WHEN t.`duration`>=31 AND t.`duration`<61 THEN t.device_id END) AS `duration_60`," +
		"COUNT(CASE WHEN t.`duration`>=61 AND t.`duration`<180 THEN t.device_id END) AS `duration_180`," +
		"COUNT(CASE WHEN t.`duration`>=181 AND t.`duration`<600 THEN t.device_id END) AS `duration_600`," +
		"COUNT(CASE WHEN t.`duration`>=601 AND t.`duration`<1800 THEN t.device_id END) AS `duration_1800`," +
		"COUNT(CASE WHEN t.`duration`>=1801  THEN t.device_id END) AS `duration_1800_plus`" +
		" FROM (" +
		"SELECT DATE(al.`date`)`date`,al.`device_id`,al.`duration`,rd.`ch`,rd.`app_version_name`AS `app_version` " +
		"FROM `activate_log` al LEFT JOIN `report_devices` rd ON rd.`dev_id`=al.`device_id` WHERE al.`date`>=? AND al.`date`<=?) " +
		"t GROUP BY t.`date`,t.`ch`,t.`app_version`) " +
		"ON DUPLICATE KEY UPDATE `user_num`=VALUES(`user_num`),`active_num`=VALUES(`active_num`),`duration_3`=VALUES(`duration_3`),`duration_10`=VALUES(`duration_10`),`duration_30`=VALUES(`duration_30`)," +
		"`duration_60`=VALUES(`duration_60`),`duration_180`=VALUES(`duration_180`),`duration_600`=VALUES(`duration_600`),`duration_1800`=VALUES(`duration_1800`),`duration_1800_plus`=VALUES(`duration_1800_plus`)"

	_, err := db.DB().Exec(sqlStr, start.Format("20060102"), end.Format("20060102"))
	if err != nil {
		log.Err("durationAndActiveErr", err.Error())
	}
}

// 使用时长，启动次数原始数据

// 更新昨天的数据
func yesterdayLogData() {

	var (
		now = time.Now()
	)

	//第二天2时
	nextMidnight := time.Date(now.Year(), now.Month(), now.Day()+1, 2, 0, 0, 0, now.Location())
	// 计算到下一个时间间隔
	duration := nextMidnight.Sub(now)

	// 设置定时器
	timer := time.NewTimer(duration)
	defer timer.Stop()

	for {
		select {
		case <-timer.C:
			now = time.Now()

			yesterday := now.AddDate(0, 0, -1)
			doActivateLog(yesterday, yesterday)

			durationAndActive(yesterday, yesterday)

			// 重新设置定时器为下一个凌晨
			nextMidnight = time.Date(now.Year(), now.Month(), now.Day()+1, 2, 0, 0, 0, now.Location())
			timer.Reset(nextMidnight.Sub(now))
		}
	}
}

func loadActivateLog(start, end time.Time) []*model.UserStartupsLog {
	var (
		list []*model.UserStartupsLog
	)

	startTime := start.Format("20060102")
	endTime := end.Format("20060102")

	querySql := "SELECT al.`device_id`,IFNULL(rd.`ch`,'') `channel`,IFNULL(rd.`app_version_name`,'') `app_version`,COUNT(al.`device_id`)`startup_count` ," +
		"SUM(al.`duration`)`use_duration`,DATE(al.`date`)`record_date` " +
		"FROM `activate_log` al LEFT JOIN `report_devices` rd ON rd.`dev_id`=al.`device_id` " +
		"WHERE al.`date`>=? AND al.`date`<=? " +
		"GROUP BY al.`date`,al.`device_id`"

	rows, err := db.DB().Query(querySql, startTime, endTime)
	if err != nil {
		log.Err("loadActivateLogErr", err.Error(), querySql, startTime, endTime)
		return list
	}
	defer rows.Close()

	for rows.Next() {
		item := &model.UserStartupsLog{}
		if err = rows.Scan(&item.DeviceId, &item.Channel, &item.AppVersion, &item.StartupCount, &item.UseDuration, &item.RecordDate); err != nil {
			log.Err("loadActivateLogErr", err.Error(), querySql, startTime, endTime)
			return list
		}
		date, _ := time.Parse("2006-01-02", string(item.RecordDate))
		year, week := date.ISOWeek()
		item.StatYearMonth = convert.Atoi(fmt.Sprintf("%v%v", year, fmt.Sprintf("%02d", int(date.Month()))))
		item.StatYearWeek = convert.Atoi(fmt.Sprintf("%v%v", year, fmt.Sprintf("%02d", week)))
		list = append(list, item)
	}

	return list
}

// 启动和时长日志
func saveStartupsLog(list []*model.UserStartupsLog) {
	sql, batchVals, err := formatStruct.BatchFormatAddSql(list, "user_startups_log", "id")
	if err != nil {
		log.Err("saveStartupsLogErr", err.Error())
		return
	}
	if _, err = db.DB().Exec(sql+" ON DUPLICATE KEY UPDATE `startup_count`=VALUES(`startup_count`),`use_duration`=VALUES(`use_duration`)", batchVals...); err != nil {
		log.Err("saveStartupsLogErr", err.Error())
	}
}
