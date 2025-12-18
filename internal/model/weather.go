package model

type WeatherData struct {
	Code       string         `json:"code"`
	UpdateTime string         `json:"updateTime"`
	FxLink     string         `json:"fxLink"`
	Now        NowWeatherData `json:"now"`
	Daily      []DailyData    `json:"daily"`
	Hours      []HoursData    `json:"hourly"`
	Refer      Refer          `json:"refer"`
}

type NowWeatherData struct {
	ObsTime   string `json:"obsTime"`
	Temp      string `json:"temp"`
	FeelsLike string `json:"feelsLike"`
	Icon      string `json:"icon"`
	Text      string `json:"text"`
	Wind360   string `json:"wind360"`
	WindDir   string `json:"windDir"`
	WindScale string `json:"windScale"`
	WindSpeed string `json:"windSpeed"`
	Humidity  string `json:"humidity"`
	Precip    string `json:"precip"`
	Pressure  string `json:"pressure"`
	Vis       string `json:"vis"`
	Cloud     string `json:"cloud"`
	Dew       string `json:"dew"`
}

type Refer struct {
	Sources []string `json:"sources"`
	License []string `json:"license"`
}

type DailyData struct {
	FxDate         string `json:"fxDate"`
	Sunrise        string `json:"sunrise"`
	Sunset         string `json:"sunset"`
	Moonrise       string `json:"moonrise"`
	Moonset        string `json:"moonset"`
	MoonPhase      string `json:"moonPhase"`
	MoonPhaseIcon  string `json:"moonPhaseIcon"`
	TempMax        string `json:"tempMax"`
	TempMin        string `json:"tempMin"`
	IconDay        string `json:"iconDay"`
	TextDay        string `json:"textDay"`
	IconNight      string `json:"iconNight"`
	TextNight      string `json:"textNight"`
	Wind360Day     string `json:"wind360Day"`
	WindDirDay     string `json:"windDirDay"`
	WindScaleDay   string `json:"windScaleDay"`
	WindSpeedDay   string `json:"windSpeedDay"`
	Wind360Night   string `json:"wind360Night"`
	WindDirNight   string `json:"windDirNight"`
	WindScaleNight string `json:"windScaleNight"`
	WindSpeedNight string `json:"windSpeedNight"`
	Humidity       string `json:"humidity"`
	Precip         string `json:"precip"`
	Pressure       string `json:"pressure"`
	Vis            string `json:"vis"`
	Cloud          string `json:"cloud"`
	UvIndex        string `json:"uvIndex"`
}

type CityData struct {
	Code     string         `json:"code"`
	Location []LocationData `json:"location"`
	Refer    Refer          `json:"refer"`
}

type LocationData struct {
	Name      string `json:"name"`
	ID        string `json:"id"`
	Lat       string `json:"lat"`
	Lon       string `json:"lon"`
	Adm2      string `json:"adm2"`
	Adm1      string `json:"adm1"`
	Country   string `json:"country"`
	TZ        string `json:"tz"`
	UtcOffset string `json:"utcOffset"`
	IsDst     string `json:"isDst"`
	Type      string `json:"type"`
	Rank      string `json:"rank"`
	FxLink    string `json:"fxLink"`
}

type HoursData struct {
	FxTime    string `json:"fxTime"`
	Temp      string `json:"temp"`
	Icon      string `json:"icon"`
	Text      string `json:"text"`
	Wind360   string `json:"wind360"`
	WindDir   string `json:"windDir"`
	WindScale string `json:"windScale"`
	WindSpeed string `json:"windSpeed"`
	Humidity  string `json:"humidity"`
	Pop       string `json:"pop"`
	Precip    string `json:"precip"`
	Pressure  string `json:"pressure"`
	Cloud     string `json:"cloud"`
	Dew       string `json:"dew"`
}

// 热门城市信息
type HotCityData struct {
	Code        string         `json:"code"`
	TopCityList []LocationData `json:"topCityList"`
	Refer       Refer          `json:"refer"`
}

/******************* 空气质量 **********************/
// 实时空气质量数据
type AirQualityData struct {
	Metadata   Metadata    `json:"metadata"`
	Indexes    []Index     `json:"indexes"`
	Pollutants []Pollutant `json:"pollutants"`
	Stations   []Stations  `json:"stations"`
}

// 空气质量小时预报数据
type AirQualityHourlyData struct {
	Metadata Metadata     `json:"metadata"`
	Hours    []HourlyData `json:"hours"`
}

// 空气质量每日预报数据
type AirQualityDailyData struct {
	Metadata Metadata `json:"metadata"`
	Days     []Days   `json:"days"`
}

// 每小时数据
type HourlyData struct {
	ForecastTime string      `json:"forecastTime"`
	Indexes      []Index     `json:"indexes"`
	Pollutants   []Pollutant `json:"pollutants"` // 注意：此数组为空，但保留结构
}

// 每日数据
type Days struct {
	ForecastStartTime string      `json:"forecastStartTime"`
	ForecastEndTime   string      `json:"forecastEndTime"`
	Indexes           []Index     `json:"indexes"`
	Pollutants        []Pollutant `json:"pollutants"`
}

// 元数据
type Metadata struct {
	Tag string `json:"tag"`
}

// 空气质量指数
type Index struct {
	Code             string           `json:"code"`
	Name             string           `json:"name"`
	AQI              int              `json:"aqi"`
	AQIDisplay       string           `json:"aqiDisplay"`
	Level            string           `json:"level"`
	Category         string           `json:"category"`
	Color            Color            `json:"color"`
	PrimaryPollutant PrimaryPollutant `json:"primaryPollutant"`
	Health           Health           `json:"health"`
}

// 颜色信息
type Color struct {
	Red   int `json:"red"`
	Green int `json:"green"`
	Blue  int `json:"blue"`
	Alpha int `json:"alpha"`
}

// 主要污染物
type PrimaryPollutant struct {
	Code     string `json:"code"`
	Name     string `json:"name"`
	FullName string `json:"fullName"`
}

// 健康影响和建议
type Health struct {
	Effect string `json:"effect"`
	Advice Advice `json:"advice"`
}

// 建议
type Advice struct {
	GeneralPopulation   string `json:"generalPopulation"`
	SensitivePopulation string `json:"sensitivePopulation"`
}

// 污染物
type Pollutant struct {
	Code          string        `json:"code"`
	Name          string        `json:"name"`
	FullName      string        `json:"fullName"`
	Concentration Concentration `json:"concentration"`
	SubIndexes    []SubIndex    `json:"subIndexes"`
}

// 浓度
type Concentration struct {
	Value float64 `json:"value"`
	Unit  string  `json:"unit"`
}

// 子指数
type SubIndex struct {
	Code       string `json:"code"`
	AQI        int    `json:"aqi"`
	AQIDisplay string `json:"aqiDisplay"`
}

// 监测站
type Stations struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

/****************** 天气指数数据 *****************/
// 天气指数数据
type WeatherIndexData struct {
	Code       string       `json:"code"`
	UpdateTime string       `json:"updateTime"`
	FxLink     string       `json:"fxLink"`
	Daily      []DailyIndex `json:"daily"`
	Refer      ReferInfo    `json:"refer"`
}

// 每日指数
type DailyIndex struct {
	Date      string `json:"date"`
	DailyType string `json:"type"`
	Name      string `json:"name"`
	Level     string `json:"level"`
	Category  string `json:"category"`
	Text      string `json:"text"`
}

// 参考信息
type ReferInfo struct {
	Sources []string `json:"sources"`
	License []string `json:"license"`
}
