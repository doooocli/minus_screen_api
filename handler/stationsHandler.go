package handler

import (
	"errors"
	"fmt"
	"go.manyji.com/lib/formatStruct"
	"go.manyji.com/lib/json"
	"go.manyji.com/lib/log"
	"io"
	"minus_screen_api/internal/common"
	"minus_screen_api/internal/db"
	"minus_screen_api/internal/model"
	"minus_screen_api/internal/server"
	"net/url"
)

const (
	SearchStationURI = "/json/stations/search" // 电台高级搜索
	CheckURI         = "/json/checks"          // 电台站点在线检查
	SearchByUuidURI  = "/json/stations/byuuid" // 通过uuid搜索
)

type StationsHandler struct{}

func (m *StationsHandler) GetRegionStations(ctx *server.Context) (interface{}, error) {
	req := []common.CheckArgMap{
		{Key: "region", Msg: "缺少国家地区参数"},
		// {Key: "module", Msg: "缺少模块ID"},
	}

	if err := common.CheckArgRequired(ctx.Args, req...); err != nil {
		return nil, err
	}

	// mid := ctx.Args.Get("module")
	region := ctx.Args.Get("region")
	limit := ctx.Args.Get("limit")
	if limit == "" {
		limit = "100"
	}
	offset := ctx.Args.Get("offset")
	if offset == "" {
		offset = "0"
	}
	list, err := getRegionStationList(region, limit, offset)
	if err != nil {
		return nil, errors.New("没有更多的电台了")
	}
	// index := common.GetRandNum(len(list))
	// 检测电台站点是否在线
	//for index := len(list) - 1; index >= 0; index-- {
	//	uuid := list[index].StationUUID
	//	checksList := FetchChecks(mid, uuid)
	//	if checksList == nil || len(checksList) == 0 {
	//		log.Err(uuid, errors.New("该电台没有可用的信号源！"))
	//		continue
	//	}
	//	for _, check := range checksList {
	//		if check.OK == 1 {
	//			flag = true
	//			station = list[index]
	//			break
	//		}
	//	}
	//	if flag {
	//		break
	//	}
	//}

	return list, nil
}

func getRegionStationList(region, limit, offset string) ([]*model.StationData, error) {
	var (
		// station *model.StationData
		list []*model.StationData
	)
	var querySQL = "SELECT " + formatStruct.ParseStructFields(&model.StationData{}).ColsToString() +
		" FROM stations_resource sr WHERE sr.country_code=? ORDER BY votes DESC LIMIT ? OFFSET ?;"
	rows, err := db.DB().Query(querySQL, region, limit, offset)
	if err != nil {
		log.Err(err)
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		info := &model.StationData{}
		if err = rows.Scan(formatStruct.ParseStructFields(info).GetPtrs()...); err != nil {
			log.Err(err)
			return nil, err
		}
		list = append(list, info)
	}
	return list, nil
}

func (m *StationsHandler) Search(ctx *server.Context) (interface{}, error) {
	var (
		list       []*model.StationData
		where      string
		filedValue []interface{}
	)

	keyword := ctx.Args.Get("keyword")
	if keyword != "" {
		where = "WHERE name LIKE ? OR state LIKE ? OR country LIKE ? OR language LIKE ? "
		filedValue = append(filedValue, "%"+keyword+"%", "%"+keyword+"%", "%"+keyword+"%", "%"+keyword+"%")
	}
	limit := ctx.Args.Get("limit")
	if limit == "" {
		limit = "100"
	}
	offset := ctx.Args.Get("offset")
	if offset == "" {
		offset = "0"
	}

	var querySQL = "SELECT " + formatStruct.ParseStructFields(&model.StationData{}).ColsToString() +
		" FROM stations_resource " + where + "ORDER BY votes DESC LIMIT ? OFFSET ?;"
	rows, err := db.DB().Query(querySQL, append(filedValue, limit, offset)...)
	if err != nil {
		log.Err(err)
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		info := &model.StationData{}
		if err = rows.Scan(formatStruct.ParseStructFields(info).GetPtrs()...); err != nil {
			log.Err(err)
			return nil, err
		}
		list = append(list, info)
	}
	return list, nil
}

func (m *StationsHandler) GetCountries(ctx *server.Context) (interface{}, error) {
	var (
		list []*model.StationCountry
	)

	limit := ctx.Args.Get("limit")
	if limit == "" {
		limit = "100"
	}
	offset := ctx.Args.Get("offset")
	if offset == "" {
		offset = "0"
	}

	querySQL := "SELECT " + formatStruct.ParseStructFields(&model.StationCountry{}).ColsToString() +
		" FROM stations_resource GROUP BY country,country_code ORDER BY country LIMIT ? OFFSET ?;"
	rows, err := db.DB().Query(querySQL, limit, offset)
	if err != nil {
		log.Err(err)
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		info := &model.StationCountry{}
		if err = rows.Scan(formatStruct.ParseStructFields(info).GetPtrs()...); err != nil {
			log.Err(err)
			return nil, err
		}
		list = append(list, info)
	}
	return list, nil
}

func (m *StationsHandler) GetStationByUUID(ctx *server.Context) (interface{}, error) {
	req := []common.CheckArgMap{
		{Key: "module", Msg: "缺少模块ID"},
		{Key: "station_uuid", Msg: "缺少电台uuid参数"},
	}
	err := common.CheckArgRequired(ctx.Args, req...)
	if err != nil {
		return nil, err
	}
	mid := ctx.Args.Get("module")
	uuid := ctx.Args.Get("station_uuid")
	station := FetchStationsByUuid(mid, uuid)
	if station == nil {
		return nil, errors.New("搜索不到该uuid的电台")
	}
	return station, nil
}

func FetchStations(moduleId string, name string, countryCode string, language string) []*model.Station {
	var stations []*model.Station
	q := url.Values{}
	if name != "" {
		q.Set("name", name)
	}
	if countryCode != "" {
		q.Set("countrycode", countryCode)
	}
	if language != "" {
		q.Set("language", language)
	}
	q.Set("codec", "MP3")
	q.Set("order", "votes") // 排序
	res, err := doRequest(GenerateURL(moduleId, SearchStationURI, ""), "", q)
	if err != nil {
		log.Err("FetchStations doRequest:", err.Error())
		return nil
	}
	defer res.Body.Close()
	info, _ := io.ReadAll(res.Body)
	if res.StatusCode != 200 {
		log.Err("FetchStations res fail:", res.StatusCode, string(info))
		return nil
	}
	if err := json.Unmarshal(info, &stations); err != nil {
		// log.Debug(string(info))
		fmt.Println("Unmarshal fail:", string(info))
		log.Err("FetchStations Unmarshal", err.Error())
		return nil
	}
	return stations
}

func FetchStationsByUuid(moduleId string, uuid string) *model.Station {
	var stations []*model.Station
	q := url.Values{}
	q.Set("uuids", uuid)
	res, err := doRequest(GenerateURL(moduleId, SearchByUuidURI, ""), "", q)
	if err != nil {
		log.Err("FetchStationsByUuid doRequest:", err.Error())
		return nil
	}
	defer res.Body.Close()
	info, _ := io.ReadAll(res.Body)
	if res.StatusCode != 200 {
		log.Err("FetchStationsByUuid res fail:", res.StatusCode, string(info))
		return nil
	}
	if err := json.Unmarshal(info, &stations); err != nil {
		// log.Debug(string(info))
		// fmt.Println("Unmarshal fail:", string(info))
		log.Err("FetchStationsByUuid Unmarshal", err.Error())
		return nil
	}
	if len(stations) < 1 {
		log.Err(errors.New("FetchStationsByUuid stations is empty"))
		return nil
	}
	return stations[0]
}

func GenerateURL(moduleId string, uri string, term string) string {
	s := GetModuleConfigHtmlUrl(moduleId)
	return s + uri + term
}

func FetchChecks(moduleId string, UUID string) []*model.Check {
	var checks []*model.Check
	res, err := doRequest(GenerateURL(moduleId, CheckURI, "/"+UUID), "", nil)
	if err != nil {
		log.Err("FetchChecks doRequest:", err.Error())
		return nil
	}
	defer res.Body.Close()
	info, _ := io.ReadAll(res.Body)
	if res.StatusCode != 200 {
		log.Err("FetchChecks res fail:", res.StatusCode, string(info))
		return nil
	}
	if err := json.Unmarshal(info, &checks); err != nil {
		log.Err("FetchChecks Unmarshal", err.Error())
		return nil
	}
	return checks
}

func getLanguage(langShort string) string {
	var language string
	querySQL := `SELECT name_en FROM lang WHERE short=?;`
	_ = db.DB().QueryRow(querySQL, langShort).Scan(&language)
	if language == "" {
		language = "english"
	}
	return language
}
