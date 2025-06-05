package yfinance

type Stock struct {
	Meta struct {
		Currency             string
		Symbol               string
		ExchangeName         string
		FullExchangeName     string
		InstrumentType       string
		FirstTradeDate       int64
		RegularMarketTime    int64
		GmtOffset            int64 `json:"gmtoffset"`
		Timezone             string
		ExchangeTimezoneName string
		FiftyTwoWeekHigh     float64
		FiftyTwoWeekLow      float64
		RegularMarketPrice   float64
		RegularMarketDayHigh float64
		RegularMarketDayLow  float64
		RegularMarketVolume  float64
		ChartPreviousClose   float64
		PreviousClose        float64
		LongName             string
		ShortName            string
		Scale                int64
		PriceHint            int64
		CurrentTradingPeriod struct {
			Pre     TradingPeriod
			Regular TradingPeriod
			Post    TradingPeriod
		}
		DataGranularity string
		ValidRanges     []string
	}
	Timestamp  []int64
	Indicators struct {
		Quote []struct {
			Low    []float64
			Volume []float64
			High   []float64
			Open   []float64
			Close  []float64
		}
		Unadjclose []struct {
			Unadjclose []float64
		}
		Adjclose []struct {
			Adjclose []float64
		}
	}
}

type TradingPeriod struct {
	Timezone  string
	End       int64
	Start     int64
	GmtOffset int64 `json:"gmtoffset"`
}

type Search struct {
	Quotes []struct {
		Exchange  string
		ShortName string
		Symbol    string
		LongName  string
	} `json:"quotes"`
}
