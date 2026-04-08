package main

import (
	"fmt"
	"minus_screen_report/internal/db"
	"minus_screen_report/pkg/lib/app"
	"minus_screen_report/pkg/lib/log"
	_ "minus_screen_report/pkg/lib/log/filelog"
	"time"
)

func main() {
	fmt.Println("123456")
	app.Start()
	fmt.Println("aaaa")
	log.Debug("starting")
	db.AfterDbOpen(func() {

		log.Info("db ok")
	})

	<-time.After(5 * time.Second)
}
