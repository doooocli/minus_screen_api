package handler

import (
	libcom "minus_screen_api/internal/server/com"
)

func parseUrlData(urlFileds []string, tableFileds []string, q libcom.ReqArgs) ([]string, []interface{}) {
	var (
		filedKeys  []string
		filedValue []interface{}
	)
	for index, filed := range urlFileds {
		value := q.Get(filed)
		if value != "" && value != "-1" {
			filedKeys = append(filedKeys, tableFileds[index])
			filedValue = append(filedValue, value)
		}
	}
	return filedKeys, filedValue
}
