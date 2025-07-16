package cron

import (
	"encoding/json"
	"fmt"
	"minus_screen_report/handler"
	"minus_screen_report/internal/db"
	"minus_screen_report/pkg/lib/config"
	"minus_screen_report/pkg/lib/formatStruct"
	"minus_screen_report/pkg/lib/log"
	"minus_screen_report/pkg/xgoroutine"
	"time"
)

// 日志处理，分发

var (
	interval = *config.Int64("statistics.interval", 3600, "时间间隔（秒）")
)

type dataInfo struct {
	Id      int64  `json:"id" field:"id"`
	Event   string `json:"event" field:"event"`
	RawData string `json:"raw_data" field:"raw_data"`
}

func Statistics() {
	log.Info("cron statistics started...")

	pool := xgoroutine.NewPool(3, 16)
	pool.Start()
	defer pool.Stop()

	for {
		doHandler(pool)
		time.Sleep(time.Duration(interval) * time.Second)
	}

	log.Err("cron statistics stopping...")
}

func doHandler(pool *xgoroutine.Pool) {
	var (
		//起始
		index     int64 = 0
		now             = time.Now()
		tableName string
	)

	tableName = fmt.Sprintf("`report_log_%v`", now.Format("20060102"))

	for {
		data := loadData(tableName, index)
		if len(data) < 1 {
			return
		}

		index = data[len(data)-1].Id
		for _, v := range data {
			if len(v.RawData) != 0 {
				item := handler.ReportApiBaseData{}
				if err := json.Unmarshal([]byte(v.RawData), &item); err != nil {
					log.Err(err)
					continue
				}
				pool.Submit(func() {
					handler.DoReportApiData(&item)
				})
			}
		}

		//更新已处理
		updateSql := fmt.Sprintf("UPDATE %v SET `done`=1 WHERE id<=?", tableName)
		if _, err := db.DB().Exec(updateSql, index); err != nil {
			log.Err(err, updateSql)
		}
	}
}

func loadData(tableName string, index int64) []dataInfo {
	var (
		list []dataInfo
	)

	querySql := fmt.Sprintf("SELECT rl.`id`,rl.`event`,rl.`raw_data` FROM %v rl WHERE rl.`done`=0 and rl.`id`>? ORDER BY rl.`id` ASC LIMIT 200",
		tableName)

	rows, err := db.DB().Query(querySql, index)
	if err != nil {
		log.Err(err, querySql)
		return list
	}
	defer rows.Close()

	for rows.Next() {
		item := dataInfo{}
		if err = rows.Scan(formatStruct.ParseStructFields(&item).GetPtrs()...); err != nil {
			log.Err(err, querySql)
			continue
		}
		list = append(list, item)
	}

	return list
}
