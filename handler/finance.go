package handler

import (
    "errors"
    "fmt"
    "go.manyji.com/lib/config"
    "go.manyji.com/lib/formatStruct"
    "go.manyji.com/lib/json"
    "go.manyji.com/lib/log"
    "math/rand"
    "minus_screen_api/cache"
    "minus_screen_api/internal/common"
    "minus_screen_api/internal/db"
    "minus_screen_api/internal/model"
    "minus_screen_api/internal/server"
    "minus_screen_api/pkg/errorMsg"
    "minus_screen_api/pkg/xgoroutine"
    "minus_screen_api/pkg/yfinance"
    "strconv"
    "time"
)

var (
    proxyUrl          = *config.String("http.proxy", "", "代理 url")
    daySeconds  int64 = 86400
    periodRange       = map[string]string{
        "1D":  yfinance.RangeOneDay,
        "1W":  yfinance.RangeOneWeek,
        "1M":  yfinance.RangeOneMonth,
        "3M":  yfinance.RangeThreeMonths,
        "6M":  yfinance.RangeSixMonths,
        "YTD": yfinance.RangeYTD,
        "1Y":  yfinance.RangeOneYear,
    }
)

type FinanceHandler struct {
    pool *xgoroutine.Pool
}

func NewFinanceHandler() *FinanceHandler {
    pool := xgoroutine.NewPool(3, 16)
    pool.Start()

    return &FinanceHandler{
        pool: pool,
    }
}

// 推荐股票列表
func (h *FinanceHandler) GetRecommendTickers(ctx *server.Context) (interface{}, error) {
    //道琼斯工业平均指数（DJIA）
    //标普500指数（S&P 500）ES=F
    //纳斯达克综合指数（NASDAQ）NQ=F
    //英国富时100指数（FTSE 100）^FTSE
    //德国DAX指数  ^GDAXI
    //法国CAC40指数  ^FCHI
    //日经225指数（Nikkei 225）^N225
    //香港恒生指数（HSI）^HSI
    //沪深300指数 000300.SS

    tickersCache, err := cache.GetRecommendTickersCache()
    if err != nil && err.Error() != "redigo: nil returned" {
        log.Err("GetRecommendTickersCacheErr", err)
    }

    if len(tickersCache) > 0 {
        return map[string]interface{}{
            "list": tickersCache,
        }, nil
    }

    querySql := "select " + formatStruct.ParseStructFields(&model.RecommendSymbol{}).ColsToString() +
        " from `stock_list` where status=1 " +
        " order by `weight` desc"
    rows, err := db.DB().Query(querySql)
    if err != nil {
        log.Err("SelectStockListErr", err.Error(), querySql)
        return map[string]interface{}{
            "list": []model.RecommendSymbol{},
        }, nil
    }

    defer rows.Close()

    list := []model.RecommendSymbol{}

    for rows.Next() {
        item := model.RecommendSymbol{}
        if err = rows.Scan(formatStruct.ParseStructFields(&item).GetPtrs()...); err != nil {
            log.Err(fmt.Sprintf("SelectStockListErr %+v %v", err, querySql))
            break
        }
        list = append(list, item)
    }

    if len(list) > 0 {
        if err = cache.SetRecommendTickersCache(list); err != nil {
            log.Err("SetRecommendTickersCacheErr", err.Error())
        }
    }

    /*tickers := []string{"DJIA", "ES=F", "NQ=F", "^FTSE", "^GDAXI", "^FCHI", "^N225", "^HSI", "000300.SS"}
      companyName := []string{"道琼斯工业平均指数", "标普500指数", "纳斯达克综合指数", "英国富时100指数", "德国DAX指数", "法国CAC40指数",
      	"日经225指数", "香港恒生指数", "沪深300指数"}

      list := make([]model.RecommendSymbol, 0, len(tickers))

      for index := range tickers {
      	list = append(list, model.RecommendSymbol{
      		CompanyName: companyName[index],
      		Symbol:      tickers[index],
      	})
      }*/

    return map[string]interface{}{
        "list": list,
    }, nil
}

// 指定period 获取某股票数据
func (h *FinanceHandler) GetFinanceInfoByPeriod(ctx *server.Context) (*model.PeriodStockInfoResp, error) {
    // log.Debug("GetFinanceInfoByPeriod")

    var (
        period string
        err    error

        dataInfo *model.PeriodStockInfoResp
    )

    if !ctx.Args.Has("period") || ctx.Args.Get("period") == "" {
        return nil, errors.New(errorMsg.ParamError)
    }

    if !ctx.Args.Has("symbol") || ctx.Args.Get("symbol") == "" {
        return nil, errors.New(errorMsg.ParamError)
    }

    period = periodRange[ctx.Args.Get("period")]

    //实时数据
    if period == yfinance.RangeOneDay {
        //1d  实时数据
        return h.GetFinanceLiveInfo(ctx)
    }

    //从缓存拿
    dataInfo, err = cache.GetPeriodStockInfoCache(ctx.Args.Get("symbol"), period)
    if err != nil && err.Error() != "redigo: nil returned" {
        log.Err("GetPeriodStockInfoCache err", err.Error(), ctx.Args.Get("symbol"), period)
    }
    if dataInfo != nil {
        return dataInfo, nil
    }
    // 请求接口数据
    dataInfo, err = h.doRequestPeriodData(ctx, period)
    if err != nil {
        log.Err("GetPeriodStockInfoCache doRequestPeriodData err", err.Error(), ctx.Args.Get("symbol"))
    }
    //if h.pool != nil {
    //	h.pool.Submit(func() {
    //		time.Sleep(time.Second * 3)
    //		dataInfo, err = h.doRequestPeriodData(ctx, period)
    //		if err != nil {
    //			log.Err("GetPeriodStockInfoCache doRequestPeriodData err", err.Error(), ctx.Args.Get("symbol"))
    //		}
    //	})
    //}
    if dataInfo != nil {
        return dataInfo, nil
    }

    dataInfo, err = h.getStockDataFromDB(ctx.Args.Get("symbol"), period)
    if err != nil {
        log.Err("GetPeriodStockInfoCache getStockDataFromDB err", err.Error(), ctx.Args.Get("symbol"))
        dataInfo = &model.PeriodStockInfoResp{
            Meta: &model.StockMeta{
                Symbol: ctx.Args.Get("symbol"),
            },
            Indicators:     []model.StockQuote{},
            YesterdayClose: 0,
        }
    }

    //go func() {
    //	if h.pool != nil {
    //		h.pool.Submit(func() {
    //			time.Sleep(time.Second * 3)
    //			_, err = h.doRequestPeriodData(ctx, period)
    //			if err != nil {
    //				log.Err("GetPeriodStockInfoCache doRequestPeriodData err", err.Error(), ctx.Args.Get("symbol"))
    //			}
    //		})
    //	}
    //}()

    return dataInfo, nil
}

func (h *FinanceHandler) doRequestPeriodData(ctx *server.Context, period string) (*model.PeriodStockInfoResp, error) {

    log.Debug("doRequestPeriodData")

    var (
        internal       = yfinance.IntervalOneDay
        meta           *model.StockMeta
        quoteMap       []model.StockQuote
        yesterdayClose float64
    )

    start, end := getRangeDate(period)
    ctx.Args.Add("start", start)
    ctx.Args.Add("end", end)

    stock, err := h.getFinanceData(ctx, internal)
    if err != nil {
        log.Err("GetFinanceLiveInfo err", err)
    }

    if stock != nil {
        meta = &model.StockMeta{
            Currency:             stock.Meta.Currency,
            Symbol:               stock.Meta.Symbol,
            ExchangeName:         stock.Meta.ExchangeName,
            FullExchangeName:     stock.Meta.FullExchangeName,
            InstrumentType:       stock.Meta.InstrumentType,
            FirstTradeDate:       stock.Meta.FirstTradeDate,
            RegularMarketTime:    stock.Meta.RegularMarketTime,
            RegularMarketPrice:   stock.Meta.RegularMarketPrice,
            GmtOffset:            stock.Meta.GmtOffset,
            Timezone:             stock.Meta.Timezone,
            ExchangeTimezoneName: stock.Meta.ExchangeTimezoneName,
            FiftyTwoWeekLow:      stock.Meta.FiftyTwoWeekLow,
            FiftyTwoWeekHigh:     stock.Meta.FiftyTwoWeekHigh,
            RegularMarketDayHigh: stock.Meta.RegularMarketDayHigh,
            RegularMarketDayLow:  stock.Meta.RegularMarketDayLow,
            RegularMarketVolume:  stock.Meta.RegularMarketVolume,
            LongName:             stock.Meta.LongName,
            ShortName:            stock.Meta.ShortName,
            ChartPreviousClose:   stock.Meta.ChartPreviousClose,
            PreviousClose:        stock.Meta.PreviousClose,
            Scale:                stock.Meta.Scale,
            PriceHint:            stock.Meta.PriceHint,
        }

        yesterdayClose = meta.ChartPreviousClose

        quoteMap = make([]model.StockQuote, 0, len(stock.Timestamp))
        for index, v := range stock.Timestamp {
            if stock.Indicators.Quote[0].Open[index] <= 0 {
                continue
            }
            quoteMap = append(quoteMap, model.StockQuote{
                Timestamp: v,
                Low:       stock.Indicators.Quote[0].Low[index],
                High:      stock.Indicators.Quote[0].High[index],
                Open:      stock.Indicators.Quote[0].Open[index],
                Close:     stock.Indicators.Quote[0].Close[index],
                Volume:    stock.Indicators.Quote[0].Volume[index],
            })
        }
    }

    respData := &model.PeriodStockInfoResp{
        Meta:           meta,
        Indicators:     quoteMap,
        YesterdayClose: yesterdayClose,
    }

    //保存到缓存
    if len(respData.Indicators) > 0 {
        lock := db.SysRedis().Lock("setPeriodStockInfoCache").Lock(10) // 上锁
        if err = cache.SetPeriodStockInfoCache(ctx.Args.Get("symbol"), period, respData); err != nil {
            log.Err("SetPeriodStockInfoCache err", err.Error(), ctx.Args.Get("symbol"), period)
        }
        lock.Unlock()
        go h.saveStockData(respData, period)
    }

    return respData, nil
}

// 某股票当天或上个交易日实时数据
func (h *FinanceHandler) GetFinanceLiveInfo(ctx *server.Context) (*model.PeriodStockInfoResp, error) {

    // log.Debug("GetFinanceLiveInfo")

    var (
        now      = time.Now()
        dataInfo *model.PeriodStockInfoResp
        err      error
    )
    dateTime := now.Format("2006-01-02")
    ctx.Args.Add("start", dateTime)
    ctx.Args.Add("end", dateTime)

    if !ctx.Args.Has("symbol") || ctx.Args.Get("symbol") == "" {
        return nil, errors.New(errorMsg.ParamError)
    }

    //缓存
    cacheData, err := cache.GetRealtimeStockInfoCache(ctx.Args.Get("symbol"))
    if err != nil && err.Error() != "redigo: nil returned" {
        log.Err("GetRealtimeStockInfoCache err", err.Error(), ctx.Args.Get("symbol"))
    }

    if cacheData != nil && len(cacheData) != 0 {
        if resp, ok := cacheData[ctx.Args.Get("symbol")]; ok {
            return resp, nil
        }
        //return cacheData[ctx.Args.Get("symbol")], nil
    }
    // 请求接口数据
    dataInfo, _ = h.doStockLive(ctx)

    //数据库
    //dataInfo, err = h.getStockDataFromDB(ctx.Args.Get("symbol"), yfinance.RangeOneDay)
    //if err != nil {
    //	log.Err("GetRealtimeStockInfoCache getStockDataFromDB err", err.Error(), ctx.Args.Get("symbol"))
    //	dataInfo = &model.PeriodStockInfoResp{
    //		Meta: &model.StockMeta{
    //			Symbol: ctx.Args.Get("symbol"),
    //		},
    //		Indicators:     []model.StockQuote{},
    //		YesterdayClose: 0,
    //	}
    //}

    return dataInfo, nil
}

func (h *FinanceHandler) LoopRequestStockLive() {
    log.Info("do loop request stock live data ========= start ===========")
    querySql := "SELECT distinct(stock)`stock` from stock_indicators_list where period='1d'"

    rows, err := db.DB().Query(querySql)
    if err != nil {
        log.Err("LoopRequestStockLiveErr", err.Error(), querySql)
        return
    }
    defer rows.Close()

    list := []string{}
    for rows.Next() {
        var stock string
        if err = rows.Scan(&stock); err != nil {
            log.Err("LoopRequestStockLiveErr", err.Error(), querySql)
            continue
        }
        list = append(list, stock)
    }

    // 必须初始化随机种子（否则每次运行生成相同的序列）
    rand.Seed(time.Now().UnixNano())
    ctx := &server.Context{
        Args: make(map[string]string),
    }
    for _, v := range list {
        ctx.Args.Set("symbol", v)
        time.Sleep(time.Second * (time.Duration(rand.Intn(5) + 1)))
        if _, err = h.doStockLive(ctx); err != nil {
            if err.Error() == "429" {
                break
            }
        }
    }

    log.Info("do loop request stock live data ========= end ===========")
}

func (h *FinanceHandler) doStockLive(ctx *server.Context) (*model.PeriodStockInfoResp, error) {
    //请求yfinance API
    stockLive, err := h.doRequestStockLive(ctx)
    if err != nil {
        log.Err("doStockLiveErr", err.Error())
        return &model.PeriodStockInfoResp{
            Meta: &model.StockMeta{
                Symbol: ctx.Args.Get("symbol"),
            },
            Indicators:     []model.StockQuote{},
            YesterdayClose: 0,
        }, err
    }

    //保存到缓存
    if stockLive != nil && len(stockLive.Indicators) > 0 {
        lock := db.SysRedis().Lock("setRealtimeStockInfoCache").Lock(10) // 上锁
        if err = cache.SetRealtimeStockInfoCache(ctx.Args.Get("symbol"), stockLive); err != nil {
            log.Err("GetRealtimeStockInfoCache err", err.Error(), ctx.Args.Get("symbol"))
        }
        lock.Unlock()
        go h.saveStockData(stockLive, yfinance.RangeOneDay)
    }

    return stockLive, nil
}

// 前一个交易日实时数据
func (h *FinanceHandler) getLastFinanceLiveInfo(symbol string, lastTime int64) (*model.PeriodStockInfoResp, error) {

    // log.Debug("GetLastFinanceLiveInfo")

    var (
        meta           *model.StockMeta
        quoteMap       []model.StockQuote
        yesterdayClose float64
    )

    ctx := &server.Context{
        Args: map[string]string{},
    }

    ctx.Args.Add("symbol", symbol)

    dateTime := time.Unix(lastTime, 0).Format("2006-01-02")
    ctx.Args.Add("start", dateTime)
    ctx.Args.Add("end", dateTime)
    //实时
    stock, err := h.getFinanceData(ctx, "5m")
    if err != nil {
        log.Err("GetLastFinanceLiveInfo err", err)
    }

    if stock != nil {
        meta = &model.StockMeta{
            Currency:             stock.Meta.Currency,
            Symbol:               stock.Meta.Symbol,
            ExchangeName:         stock.Meta.ExchangeName,
            FullExchangeName:     stock.Meta.FullExchangeName,
            InstrumentType:       stock.Meta.InstrumentType,
            FirstTradeDate:       stock.Meta.FirstTradeDate,
            RegularMarketTime:    stock.Meta.RegularMarketTime,
            RegularMarketPrice:   stock.Meta.RegularMarketPrice,
            GmtOffset:            stock.Meta.GmtOffset,
            Timezone:             stock.Meta.Timezone,
            ExchangeTimezoneName: stock.Meta.ExchangeTimezoneName,
            FiftyTwoWeekLow:      stock.Meta.FiftyTwoWeekLow,
            FiftyTwoWeekHigh:     stock.Meta.FiftyTwoWeekHigh,
            RegularMarketDayHigh: stock.Meta.RegularMarketDayHigh,
            RegularMarketDayLow:  stock.Meta.RegularMarketDayLow,

            RegularMarketVolume: stock.Meta.RegularMarketVolume,
            LongName:            stock.Meta.LongName,
            ShortName:           stock.Meta.ShortName,
            ChartPreviousClose:  stock.Meta.ChartPreviousClose,
            PreviousClose:       stock.Meta.PreviousClose,
            Scale:               stock.Meta.Scale,
            PriceHint:           stock.Meta.PriceHint,
        }
        yesterdayClose = meta.ChartPreviousClose

        quoteMap = make([]model.StockQuote, 0, len(stock.Timestamp))
        for index, v := range stock.Timestamp {
            if stock.Indicators.Quote[0].Open[index] <= 0 {
                continue
            }
            quoteMap = append(quoteMap, model.StockQuote{
                Timestamp: v,
                Low:       stock.Indicators.Quote[0].Low[index],
                High:      stock.Indicators.Quote[0].High[index],
                Open:      stock.Indicators.Quote[0].Open[index],
                Close:     stock.Indicators.Quote[0].Close[index],
                Volume:    stock.Indicators.Quote[0].Volume[index],
            })
        }
    }

    return &model.PeriodStockInfoResp{
        Meta:           meta,
        Indicators:     quoteMap,
        YesterdayClose: yesterdayClose,
    }, nil
}

func (h *FinanceHandler) doRequestStockLive(ctx *server.Context) (*model.PeriodStockInfoResp, error) {

    // log.Debug("doRequestStockLive")

    var (
        now            = time.Now()
        meta           *model.StockMeta
        quoteMap       []model.StockQuote
        yesterdayClose float64
    )
    dateTime := now.Format("2006-01-02")
    ctx.Args.Add("start", dateTime)
    ctx.Args.Add("end", dateTime)

    if !ctx.Args.Has("symbol") || ctx.Args.Get("symbol") == "" {
        return nil, errors.New(errorMsg.ParamError)
    }

    //实时
    stock, err := h.getFinanceData(ctx, "5m")
    if err != nil {
        log.Err("GetFinanceLiveInfo err", err, ctx.Args.String())
        return nil, err
    }

    if stock != nil && len(stock.Timestamp) > 0 {
        meta = &model.StockMeta{
            Currency:             stock.Meta.Currency,
            Symbol:               stock.Meta.Symbol,
            ExchangeName:         stock.Meta.ExchangeName,
            FullExchangeName:     stock.Meta.FullExchangeName,
            InstrumentType:       stock.Meta.InstrumentType,
            FirstTradeDate:       stock.Meta.FirstTradeDate,
            RegularMarketTime:    stock.Meta.RegularMarketTime,
            RegularMarketPrice:   stock.Meta.RegularMarketPrice,
            GmtOffset:            stock.Meta.GmtOffset,
            Timezone:             stock.Meta.Timezone,
            ExchangeTimezoneName: stock.Meta.ExchangeTimezoneName,
            FiftyTwoWeekLow:      stock.Meta.FiftyTwoWeekLow,
            FiftyTwoWeekHigh:     stock.Meta.FiftyTwoWeekHigh,
            RegularMarketDayHigh: stock.Meta.RegularMarketDayHigh,
            RegularMarketDayLow:  stock.Meta.RegularMarketDayLow,
            RegularMarketVolume:  stock.Meta.RegularMarketVolume,
            LongName:             stock.Meta.LongName,
            ShortName:            stock.Meta.ShortName,
            ChartPreviousClose:   stock.Meta.ChartPreviousClose,
            PreviousClose:        stock.Meta.PreviousClose,
            Scale:                stock.Meta.Scale,
            PriceHint:            stock.Meta.PriceHint,
        }

        yesterdayClose = meta.ChartPreviousClose

        quoteMap = make([]model.StockQuote, 0, len(stock.Timestamp))
        for index, v := range stock.Timestamp {
            if stock.Indicators.Quote[0].Open[index] <= 0 {
                continue
            }
            quoteMap = append(quoteMap, model.StockQuote{
                Timestamp: v,
                Low:       stock.Indicators.Quote[0].Low[index],
                High:      stock.Indicators.Quote[0].High[index],
                Open:      stock.Indicators.Quote[0].Open[index],
                Close:     stock.Indicators.Quote[0].Close[index],
                Volume:    stock.Indicators.Quote[0].Volume[index],
            })
        }
        if len(quoteMap) > 0 {
            meta.RegularMarketDayOpen = quoteMap[0].Open
        }
    } else {
        if stock != nil {
            return h.getLastFinanceLiveInfo(ctx.Args.Get("symbol"), stock.Meta.RegularMarketTime)
        }
    }

    return &model.PeriodStockInfoResp{
        Meta:           meta,
        Indicators:     quoteMap,
        YesterdayClose: yesterdayClose, //前一个交易日
    }, nil
}

// 某股票某段日期内某区间的数据 YYYY-MM-DD
func (h *FinanceHandler) GetFinanceList(ctx *server.Context) (interface{}, error) {

    var (
        internal = "1d"
    )

    if ctx.Args.Has("internal") && len(ctx.Args.Get("internal")) > 0 {
        internal = ctx.Args.Get("internal")
    }

    stock, err := h.getFinanceData(ctx, internal)
    if err != nil {
        log.Err("GetFinanceLiveInfo err", err)
    }

    if stock == nil {
        stock = &yfinance.Stock{
            Timestamp: []int64{},
            Indicators: struct {
                Quote []struct {
                    Low    []float64
                    Volume []float64
                    High   []float64
                    Open   []float64
                    Close  []float64
                }
                Unadjclose []struct{ Unadjclose []float64 }
                Adjclose   []struct{ Adjclose []float64 }
            }{Quote: []struct {
                Low    []float64
                Volume []float64
                High   []float64
                Open   []float64
                Close  []float64
            }{}},
        }
    }

    return stock, nil
}

// 判断某股票近期是否存在数据
func (h *FinanceHandler) CheckFinanceData(ctx *server.Context) (interface{}, error) {
    var (
        internal = "1d"
        status   int
        msg      string
        err      error
    )
    resp := make(map[string]interface{})
    now := time.Now()
    start := now.AddDate(0, 0, -30).Format("2006-01-02")
    end := now.Format("2006-01-02")
    ctx.Args.Add("start", start)
    ctx.Args.Add("end", end)
    // 读取缓存
    symbol := ctx.Args.Get("symbol")
    status, err = cache.GetStockStatusCache(symbol)
    if err == nil {
        switch status {
        case -1:
            msg = fmt.Sprintf("股票【%s】无效/退市/不存在", symbol)
        case 0:
            msg = fmt.Sprintf("股票【%s】无近期数据", symbol)
        case 1:
            msg = fmt.Sprintf("股票【%s】数据正常", symbol)
        }
        resp["status"] = status
        resp["msg"] = msg
        return resp, nil
    }

    stock, err := h.getFinanceData(ctx, internal)
    if stock == nil || err != nil {
        status = -1
        msg = fmt.Sprintf("股票【%s】无效/退市/不存在", symbol)
    } else if len(stock.Timestamp) == 0 {
        status = 0
        msg = fmt.Sprintf("股票【%s】无近期数据", symbol)
    } else {
        status = 1
        msg = fmt.Sprintf("股票【%s】数据正常", symbol)
    }
    // 写入股票缓存
    cache.SetStockStatusCache(symbol, status)
    resp["status"] = status
    resp["msg"] = msg
    return resp, nil
}

// 搜索股票信息
func (h *FinanceHandler) SearchFinance(ctx *server.Context) (interface{}, error) {
    var (
        list = []*model.PeriodStockInfoResp{}
    )

    symbol := ctx.Args.Get("symbol")
    if len(symbol) == 0 {
        log.Err("股票代码参数缺失", symbol)
        return nil, errors.New(errorMsg.DataError)
    }

    searchCache, err := cache.GetSearchCache(symbol)
    if err != nil {
        log.Err("GetSearchCacheErr", err.Error())
    }

    if len(searchCache) > 0 {
        return searchCache, nil
    }

    ticker, err := yfinance.SearchTicker(symbol, proxyUrl)
    if err != nil {
        log.Err("getFinanceData SearchTicker err", symbol, err)
    }

    if ticker != nil {

        for _, v := range ticker.Quotes {
            if item := doSearch(v.Symbol, proxyUrl); item != nil {
                list = append(list, item)
            }
        }
    }

    if err = cache.SetSearchCache(symbol, list); err != nil {
        log.Err("SetSearchCacheErr", err.Error())
    }

    return list, nil
}

func (h *FinanceHandler) getFinanceData(ctx *server.Context, internal string) (*yfinance.Stock, error) {
    var (
        startDate, endDate time.Time
        err                error

        symbol string
        stock  *yfinance.Stock
    )
    start := ctx.Args.Get("start") // "yyyy-mm-dd"
    end := ctx.Args.Get("end")     // "yyyy-mm-dd"
    if len(start) == 0 || len(end) == 0 {
        log.Err("日期参数缺失", start, end, internal)
        return nil, errors.New(errorMsg.DataError)
    }

    startDate, err = time.Parse("2006-01-02", start)
    endDate, err = time.Parse("2006-01-02", end)
    if err != nil {
        log.Err("日期格式错误", start, end, internal)
        return nil, errors.New(errorMsg.DataError)
    }

    symbol = ctx.Args.Get("symbol")
    if len(symbol) == 0 {
        log.Err("股票代码参数缺失", symbol, internal)
        return nil, errors.New(errorMsg.DataError)
    }

    stock, err = reqYfinance(symbol,
        time.Date(startDate.Year(), startDate.Month(), startDate.Day(), 0, 0, 0, 0, time.Local).Unix(),
        time.Date(endDate.Year(), endDate.Month(), endDate.Day(), 0, 0, 0, 0, time.Local).Unix()+86400,
        internal, proxyUrl)
    if err != nil {
        log.Err("getFinanceData reqYfinance err", start, end, symbol, internal, err)
        if err.Error() == "unexpected StatusCode: 429 Edge: Too Many Requests" {
            return nil, errors.New("429")
        }
    }

    return stock, nil
}

func (h *FinanceHandler) getStockDataFromDB(symbol string, period string) (*model.PeriodStockInfoResp, error) {

    var (
        info string
    )

    if err := db.DB().QueryRow("SELECT st.`info` FROM `stock_indicators_list` st WHERE st.`stock`=? AND st.`period`=?",
        symbol, period).Scan(&info); err != nil {
        return nil, err
    }

    data := &model.PeriodStockInfoResp{}
    if err := json.Unmarshal([]byte(info), data); err != nil {
        return nil, err
    }
    return data, nil
}

func (h *FinanceHandler) saveStockData(data *model.PeriodStockInfoResp, period string) {
    info, _ := json.Marshal(data)
    insertSql := "INSERT INTO `stock_indicators_list`(`stock`,`period`,`info`)VALUES(?,?,?) ON DUPLICATE KEY UPDATE `info`=VALUES(`info`)"
    if _, err := db.DB().Exec(insertSql, data.Meta.Symbol, period, string(info)); err != nil {
        log.Err("saveStockDataErr", err.Error(), period, string(info))
    }
}

func reqYfinance(symbol string, start, end int64, internal, proxyUrl string) (*yfinance.Stock, error) {
    return yfinance.GetStock(symbol, start, end, internal, proxyUrl)
}

func doSearch(symbol string, proxyUrl string) *model.PeriodStockInfoResp {
    var (
        meta     *model.StockMeta
        quoteMap []model.StockQuote
    )
    endTime := time.Now()
    startTime := endTime.AddDate(0, 0, -14)
    end := time.Date(endTime.Year(), endTime.Month(), endTime.Day(), 0, 0, 0, 0, time.Local).Unix() + 86400
    start := time.Date(startTime.Year(), startTime.Month(), startTime.Day(), 0, 0, 0, 0, time.Local).Unix()

    stock, err := reqYfinance(symbol, start, end, yfinance.IntervalOneDay, proxyUrl)
    if err != nil {
        log.Err("doSearch reqYfinance err", symbol, err)
    }

    if stock != nil {
        meta = &model.StockMeta{
            Currency:             stock.Meta.Currency,
            Symbol:               stock.Meta.Symbol,
            ExchangeName:         stock.Meta.ExchangeName,
            FullExchangeName:     stock.Meta.FullExchangeName,
            InstrumentType:       stock.Meta.InstrumentType,
            FirstTradeDate:       stock.Meta.FirstTradeDate,
            RegularMarketTime:    stock.Meta.RegularMarketTime,
            RegularMarketPrice:   stock.Meta.RegularMarketPrice,
            GmtOffset:            stock.Meta.GmtOffset,
            Timezone:             stock.Meta.Timezone,
            ExchangeTimezoneName: stock.Meta.ExchangeTimezoneName,
            FiftyTwoWeekLow:      stock.Meta.FiftyTwoWeekLow,
            FiftyTwoWeekHigh:     stock.Meta.FiftyTwoWeekHigh,
            RegularMarketDayHigh: stock.Meta.RegularMarketDayHigh,
            RegularMarketDayLow:  stock.Meta.RegularMarketDayLow,
            RegularMarketVolume:  stock.Meta.RegularMarketVolume,
            LongName:             stock.Meta.LongName,
            ShortName:            stock.Meta.ShortName,
            ChartPreviousClose:   stock.Meta.ChartPreviousClose,
            PreviousClose:        stock.Meta.PreviousClose,
            Scale:                stock.Meta.Scale,
            PriceHint:            stock.Meta.PriceHint,
        }

        quoteMap = make([]model.StockQuote, 0, 2)

        for index := len(stock.Timestamp) - 1; index > 0; index-- {
            if index < len(stock.Timestamp)-2 {
                break
            }
            quoteMap = append(quoteMap, model.StockQuote{
                Timestamp: stock.Timestamp[index],
                Low:       stock.Indicators.Quote[0].Low[index],
                High:      stock.Indicators.Quote[0].High[index],
                Open:      stock.Indicators.Quote[0].Open[index],
                Close:     stock.Indicators.Quote[0].Close[index],
                Volume:    stock.Indicators.Quote[0].Volume[index],
            })
        }

        if len(quoteMap) > 0 {
            meta.RegularMarketDayOpen = quoteMap[0].Open
        }

        return &model.PeriodStockInfoResp{
            Meta:           meta,
            Indicators:     quoteMap,
            YesterdayClose: meta.ChartPreviousClose,
        }
    }

    return nil
}

func getRangeDate(period string) (startDate, endDate string) {
    var (
        now = time.Now()
    )

    endDate = now.Format("2006-01-02")

    switch period {
    case yfinance.RangeOneDay:
        startDate = endDate
        break
    case yfinance.RangeOneWeek:
        startDate = time.Unix(now.Unix()-(7*daySeconds), 0).Format("2006-01-02")
        break
    case yfinance.RangeOneMonth:
        startDate = time.Unix(now.Unix()-(30*daySeconds), 0).Format("2006-01-02")
        break
    case yfinance.RangeThreeMonths:
        startDate = time.Unix(now.Unix()-(90*daySeconds), 0).Format("2006-01-02")
        break
    case yfinance.RangeSixMonths:
        startDate = time.Unix(now.Unix()-(180*daySeconds), 0).Format("2006-01-02")
        break
    case yfinance.RangeOneYear:
        startDate = time.Unix(now.Unix()-(365*daySeconds), 0).Format("2006-01-02")
        break
    case yfinance.RangeYTD:
        startDate = time.Date(now.Year(), 1, 1, 0, 0, 0, 0, time.Local).Format("2006-01-02")
        break
    }

    return
}

type StockHandler struct {
}

func (h *StockHandler) GetRecommendTickers(ctx *server.Context) (interface{}, error) {
    var (
        limit           int
        querySQL        string
        queryfiledValue []interface{}
    )

    req := []common.CheckArgMap{
        {Key: "channel", Msg: "缺少渠道参数"},
        {Key: "region", Msg: "缺少国家地区参数"},
        {Key: "lang", Msg: "缺少语言参数"},
        {Key: "module", Msg: "缺少模块ID"},
    }
    err := common.CheckArgRequired(ctx.Args, req...)
    if err != nil {
        return nil, err
    }
    // 传入参数
    filedKeys, filedValue := parseUrlData([]string{"module", "channel", "region", "lang"},
        []string{"mtd.module_id", "cl.channel_id", "cla.country_code", "cla.lang_code"}, ctx.Args)

    // 查看缓存
    key := fmt.Sprintf("%v-%v-%v-%v", filedValue[0], filedValue[1], filedValue[2], filedValue[3])
    list := cache.GetRecommendStockListCache(key)

    // 默认参数
    filedKeys = append(filedKeys, "mt.status", "mt.deleted", "cl.status", "cla.deleted")
    filedValue = append(filedValue, 1, 0, 1, 0)
    // 处理num
    if n := ctx.Args.Get("num"); n == "" {
        limit = 5
    } else {
        limit, err = strconv.Atoi(n)
        if err != nil {
            return nil, err
        }
    }

    // 缓存没有记录
    if len(list) == 0 {
        // 拼接 where
        where := common.GetWhereStr(filedKeys)

        count := 0
        var queryCountSQL = "SELECT count(*) AS count FROM module_template_detail mtd JOIN module_template mt ON mtd.template_id=mt.id " +
            "AND mtd.record_id<>-1 JOIN channel_list cl ON mt.channel_id=cl.id JOIN country_language cla ON mt.country_lang_id=cla.id " + where
        _ = db.DB().QueryRow(queryCountSQL, filedValue...).Scan(&count)

        if count == 0 {
            //判断是否存在通用语言模板
            var langCode = filedValue[3]
            var commonCount = 0
            var queryCommonCountSQL = "SELECT count(*) AS count FROM module_template mt JOIN country_language cla ON mt.country_lang_id=cla.id " +
                "WHERE mt.is_default=1 AND cla.lang_code=?;"
            _ = db.DB().QueryRow(queryCommonCountSQL, filedValue[3]).Scan(&commonCount)
            // 不存在使用默认英文
            if commonCount == 0 {
                langCode = "en"
            }
            // 通用模板
            queryfiledValue = append(queryfiledValue, filedValue[0], langCode)
            querySQL = "SELECT " + formatStruct.ParseStructFields(&model.RecommendStockTData{}).ColsToString() +
                " FROM module_template_detail mtd JOIN module_template mt ON mtd.template_id=mt.id AND mtd.record_id<>-1 " +
                "JOIN country_language cla ON mt.country_lang_id=cla.id JOIN equities sl ON mtd.record_id=sl.id " +
                "WHERE mt.status=1 AND mt.deleted=0 AND mtd.module_id=? AND cla.lang_code=? AND mt.is_default=1 ORDER BY mtd.weight DESC LIMIT ?;"
        } else {
            queryfiledValue = append(queryfiledValue, filedValue...)
            querySQL = "SELECT " + formatStruct.ParseStructFields(&model.RecommendStockTData{}).ColsToString() +
                " FROM module_template_detail mtd JOIN module_template mt ON mtd.template_id=mt.id AND " +
                "mtd.record_id<>-1 JOIN channel_list cl ON mt.channel_id=cl.id JOIN country_language cla ON " +
                "mt.country_lang_id=cla.id JOIN equities sl ON mtd.record_id=sl.id " + where + " ORDER BY mtd.weight DESC LIMIT ?;"
        }

        rows, err := db.DB().Query(querySQL, append(queryfiledValue, limit)...)
        if err != nil {
            log.Err(fmt.Sprintf("%v %+v", ctx.Args.Get("_ip"), err))
            return nil, err
        }
        defer rows.Close()
        var rank int64
        for rows.Next() {
            rank++
            info := &model.RecommendStockTData{}
            if err = rows.Scan(formatStruct.ParseStructFields(info).GetPtrs()...); err != nil {
                log.Err(err)
                return nil, err
            }
            list = append(list, info)
        }
        // 写入缓存
        cache.SetRecommendStockListCache(key, list)
    } else {
        if len(list) > limit {
            return list[0:limit], nil
        }
    }

    return list, nil
}

// V1搜索股票入口
func (h *StockHandler) SearchStock(ctx *server.Context) (interface{}, error) {
    var (
        currentOffset int
        limit         = 20
        offset        = 0
        list          []*model.SearchStockListResp
    )

    symbolKey := ctx.Args.Get("symbol")
    if len(symbolKey) == 0 {
        log.Err("股票代码参数缺失", symbolKey)
        return nil, errors.New(errorMsg.DataError)
    }
    if l := ctx.Args.Get("limit"); l != "" {
        limit, _ = strconv.Atoi(l)
    }

    if o := ctx.Args.Get("offset"); o != "" {
        offset, _ = strconv.Atoi(o)
    }
    pageLimit := limit

featList:
    count, symbolList := querySymbolList(symbolKey, limit, offset)
    if count != -1 {
        currentOffset = offset + limit
        limit = 0
        for _, v := range symbolList {
            info := cache.GetSearchStockCache(v.Symbol)
            if info == nil {
                item := doSearch(v.Symbol, proxyUrl)
                info = &model.SearchStockListResp{Symbol: v.Symbol, Name: v.Name}
                if item != nil {
                    info.StockInfo = item
                    list = append(list, info)
                } else {
                    limit++
                }
                cache.SetSearchStockCache(v.Symbol, info)
            } else {
                if info.StockInfo != nil {
                    list = append(list, info)
                } else {
                    limit++
                }
            }
        }
    }
    if len(list) < pageLimit && currentOffset < count {
        offset = currentOffset
        goto featList
    }
    resp := make(map[string]interface{})
    resp["list"] = list
    resp["current_offset"] = currentOffset
    return resp, nil
}

// 查询股票数据库
func querySymbolList(key string, limit, offset int) (int, []*model.QueryEquitiesData) {
    var (
        list  []*model.QueryEquitiesData
        count int
    )

    nameValue := fmt.Sprintf("%%%s%%", key)
    _ = db.DB().QueryRow("SELECT COUNT(*) AS count FROM equities e WHERE e.symbol=? OR e.name LIKE ?", key, nameValue).Scan(&count)
    querySql := "SELECT e.symbol,e.name FROM equities e WHERE e.symbol=? OR e.name LIKE ? LIMIT ? OFFSET ?;"
    row, err := db.DB().Query(querySql, key, nameValue, limit, offset)
    if err != nil {
        log.Err(querySql, err)
        return -1, list
    }
    defer row.Close()
    for row.Next() {
        symbol := &model.QueryEquitiesData{}
        err := row.Scan(&symbol.Symbol, &symbol.Name)
        if err != nil {
            log.Err(err)
            return -1, list
        }
        list = append(list, symbol)
    }
    return count, list
}
