package main

import (
	"fmt"
	"minus_screen_report/pkg/lib/app"
	"minus_screen_report/pkg/lib/log"
	"minus_screen_report/pkg/lib/mysql"
	"os"
	"strconv"
	"strings"
)

var (
	db, _ = mysql.Open("192.168.1.89", "root", "", "phone")
)

func main() {
	app.Start()
	rows, err := db.Query("SELECT `mcc`,`mnc`,`iso`,`countryCode`,`network` FROM `mcc` ORDER BY `id`")
	if err != nil {
		log.Fatal(err)
	}
	defer rows.Close()
	lines := []string{}
	for rows.Next() {
		var mcc, mnc, iso, code, network string
		if err := rows.Scan(&mcc, &mnc, &iso, &code, &network); err != nil {
			log.Fatal(err)
		}
		n, _ := strconv.Atoi(code)
		lines = append(lines, fmt.Sprintf("\t{`%s`, `%s`, `%s`, %d, `%s`},\n", mcc, mnc, iso, n, network))
	}
	log.Err(os.WriteFile("lines.txt", []byte(strings.Join(lines, "")), 0666))
}
