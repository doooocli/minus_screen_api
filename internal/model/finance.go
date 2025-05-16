package model

type RecommendSymbol struct {
	CompanyName string `json:"company_name"` //公司名称
	Symbol      string `json:"symbol"`       //股票代码
}

type StockMeta struct {
	Currency             string  `json:"currency"`
	Symbol               string  `json:"symbol"`
	ExchangeName         string  `json:"exchange_name"`
	InstrumentType       string  `json:"instrument_type"`
	FirstTradeDate       int64   `json:"first_trade_date"`
	GmtOffset            int64   `json:"gmt_offset"`
	Timezone             string  `json:"timezone"`
	ExchangeTimezoneName string  `json:"exchange_timezone_name"`
	FiftyTwoWeekHigh     float64 `json:"fifty_two_week_high"`
	FiftyTwoWeekLow      float64 `json:"fifty_two_week_low"`
	RegularMarketDayHigh float64 `json:"regular_market_day_high"`
	RegularMarketDayLow  float64 `json:"regular_market_day_low"`
	RegularMarketVolume  float64 `json:"regular_market_volume"`
	LongName             string  `json:"long_name"`
	ShortName            string  `json:"short_name"`
}

type StockQuote struct {
	Timestamp int64   `json:"timestamp"`
	Low       float64 `json:"low"`
	Volume    float64 `json:"volume"`
	High      float64 `json:"high"`
	Open      float64 `json:"open"`
	Close     float64 `json:"close"`
	Adjclose  float64 `json:"adjclose"`
}
