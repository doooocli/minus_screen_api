package cron

import (
	"fmt"
	"minus_screen_report/internal/db"
	"minus_screen_report/pkg/lib/log"
	"time"
)

func CheckTable() {

	var (
		now = time.Now()
	)
	//当天的表
	createTable(now.Format("20060102"))

	nextMidnight := time.Date(now.Year(), now.Month(), now.Day()+1, 0, 0, 0, 0, now.Location())
	// 计算到下一个凌晨的时间间隔
	duration := nextMidnight.Sub(now)

	log.Debug(fmt.Sprintf("CheckTable 当前时间: %v, 下一次执行时间: %v, 等待时长: %v", now, nextMidnight, duration))

	// 设置定时器
	timer := time.NewTimer(duration)
	defer timer.Stop()

	for {
		select {
		case <-timer.C:
			// 执行任务
			log.Debug(fmt.Printf("执行任务，当前时间: %v", time.Now()))
			// 执行任务代码
			createTable(time.Now().Format("20060102"))
			deleteTable(time.Now().AddDate(0, 0, -7).Format("20060102"))

			// 重新设置定时器为下一个凌晨
			now = time.Now()
			nextMidnight = time.Date(now.Year(), now.Month(), now.Day()+1, 0, 0, 0, 0, now.Location())
			timer.Reset(nextMidnight.Sub(now))
		}
	}
}

// 检查表是否存在
func tableExists(tableName string) (bool, error) {
	var exists bool
	query := `
		SELECT EXISTS(
			SELECT 1 FROM information_schema.tables 
			WHERE table_schema = DATABASE() AND table_name = ?
		)
	`
	if err := db.DB().QueryRow(query, tableName).Scan(&exists); err != nil {
		return false, err
	}
	return exists, nil
}

// 删除七天前的表
func deleteTable(tableName string) {
	//time.Now().AddDate(0, 0, -7).Format("20060102")
	_, _ = db.DB().Exec(fmt.Sprintf("DROP TABLE `report_log_%v`", tableName))
}

// 建表
func createTable(tableName string) {
	query := fmt.Sprintf("CREATE TABLE IF NOT EXISTS `report_log_%v`(    `id`         BIGINT(20) UNSIGNED NOT NULL AUTO_INCREMENT COMMENT '自增ID',    `event`      VARCHAR(64) NOT NULL COMMENT '事件类型',    `raw_data`   TEXT COMMENT '内容',    `done`       tinyint(2) NOT NULL DEFAULT 0 COMMENT '处理状态，0-否 1-是',    `created_at` INT(11) NOT NULL DEFAULT '0',    PRIMARY KEY (`id`),    KEY          `module_event_idx`(`event`,`created_at`),    KEY          `date_idx`(`created_at`)) ENGINE=INNODB DEFAULT CHARSET=utf8mb4 COMMENT='数据日志';", tableName)
	if _, err := db.DB().Exec(query); err != nil {
		log.Err(err.Error())
	}
}
