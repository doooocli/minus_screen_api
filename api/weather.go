package api

import (
	"minus_screen_api/handler"
	"minus_screen_api/internal/server"
)

// 天气
type ModWeatherApi struct {
	handler *handler.WeatherHandler
}

func NewModWeatherApi(h *handler.WeatherHandler) *ModWeatherApi {
	return &ModWeatherApi{
		handler: h,
	}
}

// 获取城市信息
func (h *ModWeatherApi) API_GetCityInfo(ctx *server.Context) string {
	result, err := h.handler.GetCityInfo(ctx)
	if err != nil {
		return ctx.MakeErrResult(err.Error())
	}
	return ctx.MakeResult(result)
}

// 获取实时天气
func (h *ModWeatherApi) API_GetNowWeather(ctx *server.Context) string {
	result, err := h.handler.GetNowWeather(ctx)
	if err != nil {
		return ctx.MakeErrResult(err.Error())
	}
	return ctx.MakeResult(result)
}

// 获取每日天气预报
func (h *ModWeatherApi) API_GetDayWeather(ctx *server.Context) string {
	result, err := h.handler.GetDayWeather(ctx)
	if err != nil {
		return ctx.MakeErrResult(err.Error())
	}
	return ctx.MakeResult(result)
}

// 获取小时天气预报
func (h *ModWeatherApi) API_GetHoursWeather(ctx *server.Context) string {
	result, err := h.handler.GetHoursWeather(ctx)
	if err != nil {
		return ctx.MakeErrResult(err.Error())
	}
	return ctx.MakeResult(result)
}

// 获取热门城市
func (h *ModWeatherApi) API_GeHotCityInfo(ctx *server.Context) string {
	result, err := h.handler.GeHotCityInfo(ctx)
	if err != nil {
		return ctx.MakeErrResult(err.Error())
	}
	return ctx.MakeResult(result)
}

// 获取实时空气质量
func (h *ModWeatherApi) API_GetAirQualityData(ctx *server.Context) string {
	result, err := h.handler.GetAirQuality(ctx)
	if err != nil {
		return ctx.MakeErrResult(err.Error())
	}
	return ctx.MakeResult(result)
}

// 获取空气质量小时预报
func (h *ModWeatherApi) API_GetAirQualityHourlyData(ctx *server.Context) string {
	result, err := h.handler.GetAirQualityHourly(ctx)
	if err != nil {
		return ctx.MakeErrResult(err.Error())
	}
	return ctx.MakeResult(result)
}

// 获取空气质量每日预报
func (h *ModWeatherApi) API_GetAirQualityDailyData(ctx *server.Context) string {
	result, err := h.handler.GetAirQualityDaily(ctx)
	if err != nil {
		return ctx.MakeErrResult(err.Error())
	}
	return ctx.MakeResult(result)
}

// 获取天气指数预报
func (h *ModWeatherApi) API_GetWeatherIndexData(ctx *server.Context) string {
	result, err := h.handler.GetWeatherIndexData(ctx)
	if err != nil {
		return ctx.MakeErrResult(err.Error())
	}
	return ctx.MakeResult(result)
}
