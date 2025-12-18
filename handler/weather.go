package handler

import (
	"compress/gzip"
	"errors"
	"fmt"
	"go.manyji.com/lib/log"
	"go.manyji.com/lib/util/convert"
	"io"
	"minus_screen_api/cache"
	"minus_screen_api/internal/common"
	"minus_screen_api/internal/model"
	"minus_screen_api/internal/server"
	libcom "minus_screen_api/internal/server/com"
	"minus_screen_api/pkg/errorMsg"
	"net/http"
	"net/url"
	"sync"
)

type WeatherHandler struct {
}

// 获取城市详情
func (h *WeatherHandler) GetCityInfo(ctx *server.Context) (interface{}, error) {
	apiPath := "/geo/v2/city/lookup"
	var (
		lang   = "en"
		adm    = ""
		_range = ""
		number = "1"
	)
	if !ctx.Args.Has("location") || ctx.Args.Get("location") == "" {
		return nil, errors.New(errorMsg.ParamError)
	}
	if ctx.Args.Has("adm") && ctx.Args.Get("adm") != "" {
		adm = ctx.Args.Get("adm")
	}
	if ctx.Args.Has("range") && ctx.Args.Get("range") != "" {
		_range = ctx.Args.Get("range")
	}
	if ctx.Args.Has("number") && ctx.Args.Get("number") != "" {
		number = ctx.Args.Get("number")
	}
	if ctx.Args.Has("lang") && ctx.Args.Get("lang") != "" {
		_, lang = cache.GetLang(ctx.Args.Get("lang"))
	}
	params := map[string]string{
		"location": ctx.Args.Get("location"),
		"adm":      adm,
		"range":    _range,
		"number":   number,
		"lang":     lang,
	}
	apiUrl := createUrl(apiPath, params)
	apiData, _ := geApiData(apiUrl)
	CityData := &model.CityData{}
	err := libcom.JsonDecode(apiData, &CityData)
	if err != nil {
		log.Err("GetCityInfo json decode error.", err.Error())
		return nil, errors.New(errorMsg.DataError)
	}
	if CityData.Code != "200" {
		log.Err("GetCityInfo api data err data=", apiData)
		return nil, errors.New(errorMsg.DataError)
	}
	return map[string]interface{}{
		"location": CityData.Location,
	}, nil
}

// 获取实时天气数据
func (h *WeatherHandler) GetNowWeather(ctx *server.Context) (interface{}, error) {
	apiPath := "/v7/weather/now"
	var (
		lang     = "en"
		unit     = "m"
		cacheExp = 1800
	)
	if !ctx.Args.Has("location") || ctx.Args.Get("location") == "" {
		return nil, errors.New(errorMsg.ParamError)
	}
	if ctx.Args.Has("lang") && ctx.Args.Get("lang") != "" {
		_, lang = cache.GetLang(ctx.Args.Get("lang"))
	}
	if ctx.Args.Has("unit") && ctx.Args.Get("unit") != "" {
		unit = ctx.Args.Get("unit")
	}
	params := map[string]string{
		"location": ctx.Args.Get("location"),
		"lang":     lang,
		"unit":     unit,
	}
	apiUrl := createUrl(apiPath, params)

	awt := sync.WaitGroup{}
	awt.Add(2)

	apiData := ""
	var err error
	go func() {
		defer awt.Done()
		apiData, err = cache.GetWeatherDataCache(apiUrl)
		if apiData == "" {
			// 每日数据
			apiData, err = geApiData(apiUrl)
			if err != nil {
				log.Err("SaveWeatherDataCache url : %s error: %s", apiUrl, err.Error())
			}
			err = cache.SaveWeatherDataCache(apiUrl, apiData, cacheExp)
			if err != nil {
				log.Err("SaveWeatherDataCache url : %s error: %s", apiUrl, err.Error())
			}
		}
	}()
	threeData := map[string][]model.DailyData{}
	//三天数据
	go func() {
		defer awt.Done()
		threeData, _ = h.GetDayWeather(ctx)
	}()
	awt.Wait()
	WeatherData := &model.WeatherData{}
	err = libcom.JsonDecode(apiData, &WeatherData)
	if err != nil {
		log.Err("GetNowWeather json decode error.", apiData, err)
		return nil, errors.New(errorMsg.DataError)
	}
	if WeatherData.Code != "200" {
		log.Err("GetNowWeather api data err data=", apiData)
		return nil, errors.New(errorMsg.DataError)
	}
	today := model.DailyData{}
	if threeData["daily"] != nil && len(threeData["daily"]) > 0 {
		today = threeData["daily"][0]
	}
	return map[string]interface{}{
		"now":   WeatherData.Now,
		"today": today,
	}, nil
}

// 获取每日天气预报
func (h *WeatherHandler) GetDayWeather(ctx *server.Context) (map[string][]model.DailyData, error) {
	apiPath := "/v7/weather/"
	var (
		lang = "en"
		unit = "m"
		day  = 3
	)
	if !ctx.Args.Has("location") || ctx.Args.Get("location") == "" {
		return nil, errors.New(errorMsg.ParamError)
	}
	if ctx.Args.Has("lang") && ctx.Args.Get("lang") != "" {
		_, lang = cache.GetLang(ctx.Args.Get("lang"))
	}
	if ctx.Args.Has("unit") && ctx.Args.Get("unit") != "" {
		unit = ctx.Args.Get("unit")
	}
	if ctx.Args.Has("day") && ctx.Args.Get("day") != "" {
		day = convert.Atoi(ctx.Args.Get("day"))
	}
	ableDays := map[int]int{3: 1, 7: 1, 10: 1, 15: 1, 30: 1}
	if _, ok := ableDays[day]; !ok {
		return nil, errors.New(errorMsg.ParamError)
	}
	apiPath = fmt.Sprintf("%s%dd", apiPath, day)
	params := map[string]string{
		"location": ctx.Args.Get("location"),
		"lang":     lang,
		"unit":     unit,
	}
	apiUrl := createUrl(apiPath, params)
	apiData, err := cache.GetWeatherDataCache(apiUrl)
	if apiData == "" {
		apiData, err = geApiData(apiUrl)
		if err != nil {
			return nil, errors.New(errorMsg.DataError)
		}
		err = cache.SaveWeatherDayCache(apiUrl, apiData)
		if err != nil {
			log.Err("SaveWeatherDataCache url : %s error: %s", apiUrl, err.Error())
		}
	}
	WeatherData := &model.WeatherData{}
	err = libcom.JsonDecode(apiData, &WeatherData)
	if err != nil {
		log.Err("GetDayWeather json decode error.", apiData, err.Error())
		return nil, errors.New(errorMsg.DataError)
	}
	if WeatherData.Code != "200" {
		log.Err("GetDayWeather api data err data=", apiData)
		return nil, errors.New(errorMsg.DataError)
	}
	return map[string][]model.DailyData{
		"daily": WeatherData.Daily,
	}, nil
}

// 获取小时天气预报
func (h *WeatherHandler) GetHoursWeather(ctx *server.Context) (map[string][]model.HoursData, error) {
	apiPath := "/v7/weather/"
	var (
		lang     = "en"
		unit     = "m"
		hours    = 24
		cacheExp = 3600
	)
	if !ctx.Args.Has("location") || ctx.Args.Get("location") == "" {
		return nil, errors.New(errorMsg.ParamError)
	}
	if ctx.Args.Has("lang") && ctx.Args.Get("lang") != "" {
		_, lang = cache.GetLang(ctx.Args.Get("lang"))
	}
	if ctx.Args.Has("unit") && ctx.Args.Get("unit") != "" {
		unit = ctx.Args.Get("unit")
	}
	if ctx.Args.Has("hours") && ctx.Args.Get("hours") != "" {
		hours = convert.Atoi(ctx.Args.Get("hours"))
	}
	ableHours := map[int]int{24: 1, 72: 1, 168: 1}
	if _, ok := ableHours[hours]; !ok {
		return nil, errors.New(errorMsg.ParamError)
	}
	apiPath = fmt.Sprintf("%s%dh", apiPath, hours)
	params := map[string]string{
		"location": ctx.Args.Get("location"),
		"lang":     lang,
		"unit":     unit,
	}
	apiUrl := createUrl(apiPath, params)
	apiData, err := cache.GetWeatherDataCache(apiUrl)
	if apiData == "" {
		apiData, err = geApiData(apiUrl)
		if err != nil {
			return nil, errors.New(errorMsg.DataError)
		}
		err = cache.SaveWeatherDataCache(apiUrl, apiData, cacheExp)
		if err != nil {
			log.Err("SaveWeatherHoursCache url : %s error: %s", apiUrl, err.Error())
		}
	}
	WeatherData := &model.WeatherData{}
	err = libcom.JsonDecode(apiData, &WeatherData)
	if err != nil {
		log.Err("GetHoursWeather json decode error.", apiData, err.Error())
		return nil, errors.New(errorMsg.DataError)
	}
	if WeatherData.Code != "200" {
		log.Err("GetHoursWeather api data err data=", apiData)
		return nil, errors.New(errorMsg.DataError)
	}
	return map[string][]model.HoursData{
		"hours": WeatherData.Hours,
	}, nil
}

// 获取热门城市信息
func (h *WeatherHandler) GeHotCityInfo(ctx *server.Context) (interface{}, error) {
	apiPath := "/geo/v2/city/top"
	var (
		lang   = "en"
		_range = ""
		number = "1"
	)
	resp := make(map[string]interface{})
	if ctx.Args.Get("range") != "" {
		_range = ctx.Args.Get("range")
	}
	if ctx.Args.Get("number") != "" {
		number = ctx.Args.Get("number")
	}
	if ctx.Args.Get("lang") != "" {
		_, lang = cache.GetLang(ctx.Args.Get("lang"))
	}
	params := map[string]string{
		"range":  _range,
		"number": number,
		"lang":   lang,
	}
	key := fmt.Sprintf("%s_%s_%s", _range, lang, number)
	CityData := cache.GetHotCityListCache(key)
	if CityData != nil {
		resp["topCityList"] = CityData.TopCityList
		return resp, nil
	}
	apiUrl := createUrl(apiPath, params)
	apiData, _ := geApiData(apiUrl)

	err := libcom.JsonDecode(apiData, &CityData)
	if err != nil {
		log.Err("GetTopCityInfo json decode error.", err.Error())
		return nil, errors.New(errorMsg.DataError)
	}
	if CityData.Code != "200" {
		log.Err("GetTopCityInfo api data err data=", apiData)
		return nil, errors.New(errorMsg.DataError)
	}
	cache.SetHotCityListCache(key, CityData)
	resp["topCityList"] = CityData.TopCityList
	return resp, nil
}

// GetAirQuality 获取实时空气质量
func (h *WeatherHandler) GetAirQuality(ctx *server.Context) (interface{}, error) {
	var data model.AirQualityData
	lang := "en"
	apiPath := "/airquality/v1/current"
	resp := make(map[string]interface{})
	req := []common.CheckArgMap{
		{Key: "latitude", Msg: "缺少纬度参数"},
		{Key: "longitude", Msg: "缺少经度参数"},
	}
	err := common.CheckArgRequired(ctx.Args, req...)
	if err != nil {
		return nil, err
	}
	if ctx.Args.Get("lang") != "" {
		_, lang = cache.GetLang(ctx.Args.Get("lang"))
	}
	latitude := ctx.Args.Get("latitude")
	longitude := ctx.Args.Get("longitude")
	params := map[string]string{
		"lang": lang,
	}
	// 缓存
	//key := fmt.Sprintf("%s_%s_%s", latitude, longitude, lang)
	//airQualityData := cache.GetAirQualityCache(key)
	//if airQualityData != nil {
	//	resp["air_quality"] = airQualityData
	//	return resp, nil
	//}
	apiUrl := createUrl(fmt.Sprintf("%s/%s/%s", apiPath, latitude, longitude), params)
	apiData, _ := geApiData(apiUrl)

	err = libcom.JsonDecode(apiData, &data)
	if err != nil {
		log.Err("GetAirQualityData json decode error.", err.Error())
		return nil, errors.New(errorMsg.DataError)
	}
	// 写入缓存
	// cache.SetAirQualityCache(key, data)
	resp["air_quality"] = data
	return resp, nil
}

// GetAirQualityHourly 获取空气质量小时预报
func (h *WeatherHandler) GetAirQualityHourly(ctx *server.Context) (interface{}, error) {
	var data model.AirQualityHourlyData
	lang := "en"
	apiPath := "/airquality/v1/hourly"
	resp := make(map[string]interface{})
	req := []common.CheckArgMap{
		{Key: "latitude", Msg: "缺少纬度参数"},
		{Key: "longitude", Msg: "缺少经度参数"},
	}
	err := common.CheckArgRequired(ctx.Args, req...)
	if err != nil {
		return nil, err
	}
	if ctx.Args.Get("lang") != "" {
		_, lang = cache.GetLang(ctx.Args.Get("lang"))
	}
	latitude := ctx.Args.Get("latitude")
	longitude := ctx.Args.Get("longitude")
	params := map[string]string{
		"lang":      lang,
		"localTime": "true",
	}
	// key := fmt.Sprintf("%s_%s_%s", latitude, longitude, lang)
	// airQualityData := cache.GetAirQualityCache(key)
	//if airQualityData != nil {
	//	resp["airQualityData"] = airQualityData
	//	return resp, nil
	//}
	apiUrl := createUrl(fmt.Sprintf("%s/%s/%s", apiPath, latitude, longitude), params)
	apiData, _ := geApiData(apiUrl)

	err = libcom.JsonDecode(apiData, &data)
	if err != nil {
		log.Err("GetAirQualityData json decode error.", err.Error())
		return nil, errors.New(errorMsg.DataError)
	}
	// cache.SetAirQualityCache(key, airQualityData)
	resp["air_quality_h"] = data
	return resp, nil
}

// GetAirQualityDaily 空气质量每日预报
func (h *WeatherHandler) GetAirQualityDaily(ctx *server.Context) (interface{}, error) {
	var data model.AirQualityDailyData
	lang := "en"
	apiPath := "/airquality/v1/daily"
	resp := make(map[string]interface{})
	req := []common.CheckArgMap{
		{Key: "latitude", Msg: "缺少纬度参数"},
		{Key: "longitude", Msg: "缺少经度参数"},
	}
	err := common.CheckArgRequired(ctx.Args, req...)
	if err != nil {
		return nil, err
	}
	if ctx.Args.Get("lang") != "" {
		_, lang = cache.GetLang(ctx.Args.Get("lang"))
	}
	latitude := ctx.Args.Get("latitude")
	longitude := ctx.Args.Get("longitude")
	params := map[string]string{
		"lang":      lang,
		"localTime": "true",
	}
	// key := fmt.Sprintf("%s_%s_%s", latitude, longitude, lang)
	// data := cache.GetAirQualityCache(key)
	//if data != nil {
	//	resp["data"] = data
	//	return resp, nil
	//}
	apiUrl := createUrl(fmt.Sprintf("%s/%s/%s", apiPath, latitude, longitude), params)
	apiData, _ := geApiData(apiUrl)

	err = libcom.JsonDecode(apiData, &data)
	if err != nil {
		log.Err("GetAirQualityData json decode error.", err.Error())
		return nil, errors.New(errorMsg.DataError)
	}
	// cache.SetAirQualityCache(key, data)
	resp["air_quality_d"] = data
	return resp, nil
}

// GetWeatherIndexData 天气指数预报
func (h *WeatherHandler) GetWeatherIndexData(ctx *server.Context) (interface{}, error) {
	var data model.WeatherIndexData
	lang := "en"
	apiPath := "/v7/indices"
	resp := make(map[string]interface{})
	req := []common.CheckArgMap{
		{Key: "days", Msg: "缺少预报天数参数"},
		{Key: "location", Msg: "缺少位置参数"},
		{Key: "type", Msg: "缺少生活指数类型参数"},
	}
	err := common.CheckArgRequired(ctx.Args, req...)
	if err != nil {
		return nil, err
	}
	if ctx.Args.Get("lang") != "" {
		_, lang = cache.GetLang(ctx.Args.Get("lang"))
	}
	days := ctx.Args.Get("days")
	// 默认1d
	if days != "1d" && days != "2d" && days != "3d" {
		days = "1d"
	}
	location := ctx.Args.Get("location")
	lifeIndexType := ctx.Args.Get("type")
	params := map[string]string{
		"lang":     lang,
		"location": location,
		"type":     lifeIndexType,
	}
	// key := fmt.Sprintf("%s_%s_%s", latitude, longitude, lang)
	// airQualityData := cache.GetAirQualityCache(key)
	//if airQualityData != nil {
	//	resp["airQualityData"] = airQualityData
	//	return resp, nil
	//}
	apiUrl := createUrl(fmt.Sprintf("%s/%s", apiPath, days), params)
	apiData, _ := geApiData(apiUrl)

	err = libcom.JsonDecode(apiData, &data)
	if err != nil {
		log.Err("GetWeatherIndexData json decode error.", err.Error())
		return nil, errors.New(errorMsg.DataError)
	}
	// cache.SetAirQualityCache(key, airQualityData)
	resp["weather_index"] = data
	return resp, nil
}

// 获取接口数据
func geApiData(apiUrl string) (string, error) {
	token, err := cache.GetWeatherTokenCache()
	if err != nil {
		return "", err
	}
	// 创建请求
	req, err := http.NewRequest("GET", fmt.Sprintf("%s%s", cache.HFApi["apiUrl"], apiUrl), nil)
	if err != nil {
		log.Err("geApiData 创建请求失败: ", err)
		return "", err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", fmt.Sprintf("Bearer %s", token))
	// 告诉服务器我们支持Gzip压缩
	req.Header.Set("Accept-Encoding", "gzip")
	// 发送请求
	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		log.Err("geApiData 发送请求失败: ", err)
		return "", err
	}
	defer resp.Body.Close()
	// 判断响应是否使用Gzip压缩
	var reader io.Reader
	if resp.Header.Get("Content-Encoding") == "gzip" {
		gzReader, err := gzip.NewReader(resp.Body)
		if err != nil {
			log.Err("geApiData 解压缩数据失败: ", err)
			return "", err
		}
		defer gzReader.Close()
		reader = gzReader
	} else {
		reader = resp.Body
	}
	// 读取响应内容
	body, err := io.ReadAll(reader)
	if err != nil {
		log.Err("geApiData 读取数据失败: ", err)
		return "", err
	}
	return string(body), nil
}

// 生成接口链接
func createUrl(apiPath string, params map[string]string) string {
	values := url.Values{}
	for key, val := range params {
		values.Add(key, val)
	}
	queryString := values.Encode()
	return fmt.Sprintf("%s?%s", apiPath, queryString)
}
