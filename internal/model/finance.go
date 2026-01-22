package model

type RecommendSymbol struct {
    Id          int64  `json:"id" field:"id"`
    CompanyName string `json:"company_name" field:"company_name"` //公司名称
    Symbol      string `json:"symbol" field:"symbol"`             //股票代码
    Weight      int    `json:"weight" field:"weight"`
    Status      int    `json:"status" field:"status"` // 1-正常 2-禁用
    CreatedAt   int64  `json:"created_at" field:"created_at"`
}

type RecommendStockTData struct {
    Name   string `json:"company_name" field:"sl.name"` //股票名称
    Symbol string `json:"symbol" field:"sl.symbol"`     //股票代码
    Weight int64  `json:"weight" field:"mtd.weight"`
}

type StockMeta struct {
    Currency             string  `json:"currency"`
    Symbol               string  `json:"symbol"`
    ExchangeName         string  `json:"exchange_name"`
    FullExchangeName     string  `json:"full_exchange_name"`
    InstrumentType       string  `json:"instrument_type"`
    FirstTradeDate       int64   `json:"first_trade_date"`
    GmtOffset            int64   `json:"gmt_offset"`
    Timezone             string  `json:"timezone"`
    ExchangeTimezoneName string  `json:"exchange_timezone_name"`
    FiftyTwoWeekHigh     float64 `json:"fifty_two_week_high"`
    FiftyTwoWeekLow      float64 `json:"fifty_two_week_low"`
    RegularMarketTime    int64   `json:"regular_market_time"`
    RegularMarketPrice   float64 `json:"regular_market_price"`
    RegularMarketDayHigh float64 `json:"regular_market_day_high"`
    RegularMarketDayLow  float64 `json:"regular_market_day_low"`
    RegularMarketDayOpen float64 `json:"regular_market_day_open"`
    RegularMarketVolume  float64 `json:"regular_market_volume"`
    LongName             string  `json:"long_name"`
    ShortName            string  `json:"short_name"`
    ChartPreviousClose   float64 `json:"chart_previous_close"`
    PreviousClose        float64 `json:"previous_close"`
    Scale                int64   `json:"scale"`
    PriceHint            int64   `json:"price_hint"`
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

type PeriodStockInfoResp struct {
    Meta           *StockMeta   `json:"meta"`            //股票元信息
    Indicators     []StockQuote `json:"indicators"`      //数据指标
    YesterdayClose float64      `json:"yesterday_close"` //前一天收盘价
}

type StockList struct {
    Id     int64  `json:"id" field:"id"`
    Stock  string `json:"stock" field:"stock"`   //股票代码
    Period string `json:"period" field:"period"` //时段
    Info   string `json:"info" field:"info"`     //内容
}

type SearchStockListResp struct {
    Symbol    string               `json:"symbol"`
    Name      string               `json:"name"`
    StockInfo *PeriodStockInfoResp `json:"stock_info" `
}

type QueryEquitiesData struct {
    Symbol string `json:"symbol" field:"symbol"`
    Name   string `json:"name" field:"name"`
}
