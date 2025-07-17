package cron

import (
	"minus_screen_report/internal/db"
	"minus_screen_report/internal/model"
	"minus_screen_report/pkg/lib/config"
	"minus_screen_report/pkg/lib/formatStruct"
	"minus_screen_report/pkg/lib/log"
	"time"
)

//用户使用时长，启动次数

var (
	userCronInterval = *config.Int64("statistics.user_cron_interval", 3600, "时间间隔（秒）")
)

func UserBehaviorCron() {
	log.Debug("user behavior cron start......")

	go yesterdayActivateLogData()

	for {
		now := time.Now()
		doAction(now, now)
		time.Sleep(time.Second * time.Duration(userCronInterval))
	}

	log.Err("user behavior cron stop......")
}

func doAction(start, end time.Time) {
	logList := loadActivateLog(start, end)
	if len(logList) > 0 {
		saveStartupsLog(logList)
	}
}

// 更新昨天的数据
func yesterdayActivateLogData() {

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
			doAction(yesterday, yesterday)

			// 重新设置定时器为下一个凌晨
			nextMidnight = time.Date(now.Year(), now.Month(), now.Day()+1, 2, 0, 0, 0, now.Location())
			timer.Reset(nextMidnight.Sub(now))
		}
	}
}

func loadActivateLog(start, end time.Time) []model.UserStartupsLog {
	var (
		list []model.UserStartupsLog
	)

	startTime := start.Format("20060102")
	endTime := end.Format("20060102")

	querySql := "SELECT al.`device_id`,IFNULL(rd.`ch`,'') `channel`,IFNULL(rd.`app_version_name`,'') `app_version`,COUNT(al.`device_id`)`startup_count` ,SUM(al.`duration`)`use_duration`,DATE(al.`date`)`record_date` " +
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
		item := model.UserStartupsLog{}
		if err = rows.Scan(formatStruct.ParseStructFields(&item).GetPtrs()...); err != nil {
			log.Err("loadActivateLogErr", err.Error(), querySql, startTime, endTime)
			return list
		}
		list = append(list, item)
	}

	return list
}

// 启动和时长日志
func saveStartupsLog(list []model.UserStartupsLog) {
	sql, batchVals, err := formatStruct.BatchFormatAddSql(list, "user_startups_log", "id")
	if err != nil {
		log.Err("saveStartupsLogErr", err.Error())
		return
	}
	if _, err = db.DB().Exec(sql+" ON DUPLICATE KEY UPDATE `startup_count`=VALUES(`startup_count`),`use_duration`=VALUES(`use_duration`)", batchVals...); err != nil {
		log.Err("saveStartupsLogErr", err.Error())
	}
}
