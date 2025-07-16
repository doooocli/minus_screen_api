package main

import (
	"encoding/json"
	_ "minus_screen_report/api"
	"minus_screen_report/cron"
	"minus_screen_report/handler"
	"minus_screen_report/internal/db"
	"minus_screen_report/internal/mq"
	"minus_screen_report/internal/server"
	"minus_screen_report/pkg/lib/app"
	"minus_screen_report/pkg/lib/log"
	_ "minus_screen_report/pkg/lib/log/filelog"
	"minus_screen_report/pkg/lib/redis"
	"minus_screen_report/pkg/lib/worker"
	"time"
)

var (
	screenReportApiWorker = worker.NewDispatcher(handler.SaveReportLog)
)

func init() {
	mq.Init(handler.ScreenReportApiMq)
	mq.Init(handler.RetentionMq)
	db.AfterDbOpen(func() {
		app.Async(cron.CheckTable)
		app.Async(cron.Statistics)
		app.Async(loopReportApiData)
		app.Async(loopRetentionData)

		app.Async(cron.UserBehaviorCron)
	})
}

func loopReportApiData() {
ForEnd:
	for {
		select {
		case <-app.CTX.Done():
			break ForEnd
		default:
			receiveReportApiData()
		}
		time.Sleep(time.Second)
	}
}

func receiveReportApiData() {
	for {
		rawData, err := mq.RecvMsg(handler.ScreenReportApiMq, 0)
		if err != nil {
			if err != redis.ErrNil {
				log.Err("task mq err:", err)
			}
			break
		}
		baseData := &handler.ReportApiBaseData{}
		json.Unmarshal([]byte(rawData), baseData)
		//baseData.RawData = rawData
		screenReportApiWorker.Handle(baseData.DeviceId, baseData)
	}
}

func loopRetentionData() {
ForEnd:
	for {
		select {
		case <-app.CTX.Done():
			break ForEnd
		default:
			retentionData()
		}
		time.Sleep(time.Second)
	}
}

func retentionData() {
	for {
		rawData, err := mq.RecvMsg(handler.RetentionMq, 0)
		if err != nil {
			if err != redis.ErrNil {
				log.Err("task mq err:", err)
			}
			break
		}
		data := map[string]interface{}{}
		json.Unmarshal([]byte(rawData), &data)
		handler.Retention(data)
	}
}

func main() {
	app.Start()
	if err := server.Run(); err != nil {
		log.Err("server run failed", err)
	}
}
