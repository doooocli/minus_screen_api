package cron

import (
	"encoding/json"
	"fmt"
	"minus_screen_report/handler"
	"minus_screen_report/internal/db"
	"minus_screen_report/pkg/lib/formatStruct"
	"minus_screen_report/pkg/lib/log"
	"time"
)

type dataInfo struct {
	Id      int64  `json:"id" field:"id"`
	Event   string `json:"event" field:"event"`
	RawData string `json:"raw_data" field:"raw_data"`
}

func Statistics() {
	log.Err("cron statistics started...")
	for {
		doHandler()
		time.Sleep(time.Hour)
	}

	log.Err("cron statistics stopping...")
}

func doHandler() {
	var (
		now       = time.Now()
		tableName string
	)

	tableName = fmt.Sprintf("`report_log_%v`", now.Format("20060102"))
	data := loadData(tableName)

	if len(data) > 0 {
		for _, v := range data {
			if len(v.RawData) != 0 {
				item := handler.ReportApiBaseData{}
				if err := json.Unmarshal([]byte(v.RawData), &item); err != nil {
					log.Err(err)
				} else {
					handler.DoReportApiData(&item)
				}
			}
		}

		updateSql := fmt.Sprintf("UPDATE %v SET `done`=1 WHERE id<=?", tableName)
		if _, err := db.DB().Exec(updateSql, data[len(data)-1].Id); err != nil {
			log.Err(err, updateSql)
		}
	}
}

func loadData(tableName string) []dataInfo {
	var list []dataInfo

	querySql := fmt.Sprintf("SELECT rl.`id`,rl.`event`,rl.`raw_data` FROM %v rl WHERE rl.`done`=0 ORDER BY rl.`id` ASC LIMIT 200",
		tableName)
	rows, err := db.DB().Query(querySql)
	if err != nil {
		log.Err(err, querySql)
		return list
	}
	defer rows.Close()

	for rows.Next() {
		item := dataInfo{}
		if err := rows.Scan(formatStruct.ParseStructFields(&item).GetPtrs()...); err != nil {
			log.Err(err, querySql)
			continue
		}
		list = append(list, item)
	}

	return list
}
