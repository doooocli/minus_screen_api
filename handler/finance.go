package handler

import (
	"errors"
	"fmt"
	"go.manyji.com/lib/config"
	"go.manyji.com/lib/formatStruct"
	"go.manyji.com/lib/log"
	"go.manyji.com/lib/redis"
	"minus_screen_api/cache"
	"minus_screen_api/internal/db"
	"minus_screen_api/internal/model"
	"minus_screen_api/internal/server"
	"minus_screen_api/pkg/errorMsg"
	"minus_screen_api/pkg/yfinance"
	"sync"
	"time"
)

var (
	proxyUrl          = *config.String("yf.proxy", "", "代理 url")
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
	if err != nil && !errors.Is(err, redis.ErrNil) {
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
func (h *FinanceHandler) GetFinanceInfoByPeriod(ctx *server.Context) (map[string]interface{}, error) {

	log.Debug("GetFinanceInfoByPeriod")

	var (
		internal       = yfinance.IntervalOneDay
		period         string
		meta           *model.StockMeta
		quoteMap       []model.StockQuote
		yesterdayClose float64
	)

	if !ctx.Args.Has("period") || ctx.Args.Get("period") == "" {
		return nil, errors.New(errorMsg.ParamError)
	}

	if !ctx.Args.Has("symbol") || ctx.Args.Get("symbol") == "" {
		return nil, errors.New(errorMsg.ParamError)
	}

	period = periodRange[ctx.Args.Get("period")]

	if period == yfinance.RangeOneDay {
		//1d  实时数据
		return h.GetFinanceLiveInfo(ctx)
	}

	//从缓存拿
	stockInfoCache, err := cache.GetPeriodStockInfoCache(ctx.Args.Get("symbol"), period)
	if err != nil && !errors.Is(err, redis.ErrNil) {
		log.Err("GetPeriodStockInfoCache err", err.Error(), ctx.Args.Get("symbol"))
	}

	if stockInfoCache != nil {
		return map[string]interface{}{
			"meta":            stockInfoCache.Meta,           //股票元信息
			"indicators":      stockInfoCache.Indicators,     //数据指标
			"yesterday_close": stockInfoCache.YesterdayClose, //前一天收盘价
		}, nil
	}

	start, end := getRangeDate(period)
	ctx.Args.Add("start", start)
	ctx.Args.Add("end", end)

	stock, open, err := h.getFinanceData(ctx, internal)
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
			RegularMarketDayOpen: open,
			RegularMarketVolume:  stock.Meta.RegularMarketVolume,
			LongName:             stock.Meta.LongName,
			ShortName:            stock.Meta.ShortName,
			ChartPreviousClose:   stock.Meta.ChartPreviousClose,
			PreviousClose:        stock.Meta.PreviousClose,
			Scale:                stock.Meta.Scale,
			PriceHint:            stock.Meta.PriceHint,
		}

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

	//前一个交易日
	pre := doSearch(ctx.Args.Get("symbol"), proxyUrl)
	if pre != nil {
		if info := pre["indicators"].([]model.StockQuote); len(info) > 1 {
			yesterdayClose = info[1].Close
		}
	}

	//保存到缓存
	if len(quoteMap) > 0 {
		cacheInfo := &model.PeriodStockInfoResp{
			Meta:           meta,
			Indicators:     quoteMap,
			YesterdayClose: yesterdayClose,
		}
		if err = cache.SetPeriodStockInfoCache(ctx.Args.Get("symbol"), period, cacheInfo); err != nil {
			log.Err("SetPeriodStockInfoCache err", err.Error(), ctx.Args.Get("symbol"), period)
		}
	}

	resp := map[string]interface{}{
		"meta":            meta,           //股票元信息
		"indicators":      quoteMap,       //数据指标
		"yesterday_close": yesterdayClose, //前一天收盘价
	}

	return resp, nil
}

// 某股票当天或上个交易日实时数据
func (h *FinanceHandler) GetFinanceLiveInfo(ctx *server.Context) (map[string]interface{}, error) {

	log.Debug("GetFinanceLiveInfo")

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

	infoCache, err := cache.GetRealtimeStockInfoCache(ctx.Args.Get("symbol"))
	if err != nil {
		log.Err("GetRealtimeStockInfoCache err", err.Error(), ctx.Args.Get("symbol"))
	}

	if infoCache != nil {
		return map[string]interface{}{
			"meta":            infoCache.Meta,           //股票元信息
			"indicators":      infoCache.Indicators,     //数据指标
			"yesterday_close": infoCache.YesterdayClose, //前一天收盘价
		}, nil
	}

	//实时
	stock, open, err := h.getFinanceData(ctx, "1m")
	if err != nil {
		log.Err("GetFinanceLiveInfo err", err, ctx.Args.String())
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
			RegularMarketDayOpen: open,
			RegularMarketVolume:  stock.Meta.RegularMarketVolume,
			LongName:             stock.Meta.LongName,
			ShortName:            stock.Meta.ShortName,
			ChartPreviousClose:   stock.Meta.ChartPreviousClose,
			PreviousClose:        stock.Meta.PreviousClose,
			Scale:                stock.Meta.Scale,
			PriceHint:            stock.Meta.PriceHint,
		}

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
	} else {
		return h.GetLastFinanceLiveInfo(ctx)
	}

	//前一个交易日
	ctx.Args.Add("period", "1M")
	lastInfo, err := h.GetFinanceInfoByPeriod(ctx)
	if err != nil {
		log.Err("GetFinanceLiveInfo err", "1d", err)
	}

	if lastInfo != nil {
		if item, ok := lastInfo["indicators"]; ok {
			if list := item.([]model.StockQuote); len(list) > 0 {
				total := len(list)

				lastDay := time.Unix(list[total-1].Timestamp, 0).Day()
				if lastDay != now.Day() {
					yesterdayClose = list[total-1].Close
				} else {
					yesterdayClose = list[total-2].Close
				}
			}
		}
	} else {
		yesterdayClose = 0
	}

	//保存到缓存
	if len(quoteMap) > 0 {
		cacheInfo := &model.PeriodStockInfoResp{
			Meta:           meta,
			Indicators:     quoteMap,
			YesterdayClose: yesterdayClose,
		}
		if err = cache.SetRealtimeStockInfoCache(ctx.Args.Get("symbol"), cacheInfo); err != nil {
			log.Err("GetRealtimeStockInfoCache err", err.Error(), ctx.Args.Get("symbol"))
		}
	}

	resp := map[string]interface{}{
		"meta":            meta,           //股票元信息
		"indicators":      quoteMap,       //当天实时数据指标
		"yesterday_close": yesterdayClose, //前一天收盘价
	}

	return resp, nil
}

// 前一个交易日实时数据
func (h *FinanceHandler) GetLastFinanceLiveInfo(ctx *server.Context) (map[string]interface{}, error) {

	log.Debug("GetLastFinanceLiveInfo")

	var (
		meta           *model.StockMeta
		quoteMap       []model.StockQuote
		yesterdayClose float64
	)

	//前一个交易日
	ctx.Args.Add("period", "1M")
	lastInfo, err := h.GetFinanceInfoByPeriod(ctx)
	if err != nil {
		log.Err("GetLastFinanceLiveInfo err", "1d", err)
	}

	if lastInfo != nil {
		if item, ok := lastInfo["indicators"]; ok {
			if list := item.([]model.StockQuote); len(list) > 0 {
				total := len(list)
				yesterdayClose = list[total-2].Close

				lastDay := time.Unix(list[total-1].Timestamp, 0)
				dateTime := lastDay.Format("2006-01-02")
				ctx.Args.Add("start", dateTime)
				ctx.Args.Add("end", dateTime)
				//实时
				stock, open, err := h.getFinanceData(ctx, "1m")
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
						RegularMarketDayOpen: open,
						RegularMarketVolume:  stock.Meta.RegularMarketVolume,
						LongName:             stock.Meta.LongName,
						ShortName:            stock.Meta.ShortName,
						ChartPreviousClose:   stock.Meta.ChartPreviousClose,
						PreviousClose:        stock.Meta.PreviousClose,
						Scale:                stock.Meta.Scale,
						PriceHint:            stock.Meta.PriceHint,
					}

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
			}
		}
	} else {
		yesterdayClose = 0
	}

	//保存到缓存
	if len(quoteMap) > 0 {
		cacheInfo := &model.PeriodStockInfoResp{
			Meta:           meta,
			Indicators:     quoteMap,
			YesterdayClose: yesterdayClose,
		}
		if err = cache.SetRealtimeStockInfoCache(ctx.Args.Get("symbol"), cacheInfo); err != nil {
			log.Err("GetRealtimeStockInfoCache err", err.Error(), ctx.Args.Get("symbol"))
		}
	}

	resp := map[string]interface{}{
		"meta":            meta,           //股票元信息
		"indicators":      quoteMap,       //当天实时数据指标
		"yesterday_close": yesterdayClose, //前一天收盘价
	}

	return resp, nil
}

// 某股票某段日期内某区间的数据 YYYY-MM-DD
func (h *FinanceHandler) GetFinanceList(ctx *server.Context) (interface{}, error) {

	var (
		internal = "1d"
	)

	if ctx.Args.Has("internal") && len(ctx.Args.Get("internal")) > 0 {
		internal = ctx.Args.Get("internal")
	}

	stock, _, err := h.getFinanceData(ctx, internal)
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

// 搜索股票信息
func (h *FinanceHandler) SearchFinance(ctx *server.Context) (interface{}, error) {
	var (
		list = []interface{}{}
	)

	symbol := ctx.Args.Get("symbol")
	if len(symbol) == 0 {
		log.Err("股票代码参数缺失", symbol)
		return nil, errors.New(errorMsg.DataError)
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

	return list, nil
}

func (h *FinanceHandler) getFinanceData(ctx *server.Context, internal string) (*yfinance.Stock, float64, error) {
	var (
		startDate, endDate time.Time
		err                error

		symbol string

		stock *yfinance.Stock
		//开盘价
		open float64
	)
	start := ctx.Args.Get("start") // "yyyy-mm-dd"
	end := ctx.Args.Get("end")     // "yyyy-mm-dd"
	if len(start) == 0 || len(end) == 0 {
		log.Err("日期参数缺失", start, end, internal)
		return nil, open, errors.New(errorMsg.DataError)
	}

	startDate, err = time.Parse("2006-01-02", start)
	endDate, err = time.Parse("2006-01-02", end)
	if err != nil {
		log.Err("日期格式错误", start, end, internal)
		return nil, open, errors.New(errorMsg.DataError)
	}

	symbol = ctx.Args.Get("symbol")
	if len(symbol) == 0 {
		log.Err("股票代码参数缺失", symbol, internal)
		return nil, open, errors.New(errorMsg.DataError)
	}

	await := sync.WaitGroup{}
	await.Add(2)
	go func() {
		defer await.Done()
		stock, err = reqYfinance(symbol,
			time.Date(startDate.Year(), startDate.Month(), startDate.Day(), 0, 0, 0, 0, time.Local).Unix(),
			time.Date(endDate.Year(), endDate.Month(), endDate.Day(), 0, 0, 0, 0, time.Local).Unix()+86400,
			internal, proxyUrl)
		if err != nil {
			log.Err("getFinanceData reqYfinance err", start, end, symbol, internal, err)
		}
	}()

	go func() {
		defer await.Done()
		openInfo, err := reqYfinance(symbol, 0, 0, "1d", proxyUrl)
		if err != nil {
			log.Err("getFinanceData reqYfinance err", 0, 0, symbol, "1d", err)
		}

		if openInfo != nil && len(openInfo.Indicators.Quote) > 0 && len(openInfo.Indicators.Quote[0].Open) > 0 {
			open = openInfo.Indicators.Quote[0].Open[0]
		}
	}()

	await.Wait()
	return stock, open, nil
}

func reqYfinance(symbol string, start, end int64, internal, proxyUrl string) (*yfinance.Stock, error) {
	return yfinance.GetStock(symbol, start, end, internal, proxyUrl)
}

func doSearch(symbol string, proxyUrl string) map[string]interface{} {
	var (
		meta     *model.StockMeta
		quoteMap []model.StockQuote
		now      = time.Now()
	)

	stock, err := reqYfinance(symbol, now.Unix()-(14*daySeconds), now.Unix(), yfinance.IntervalOneDay, proxyUrl)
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
			RegularMarketDayOpen: 0,
			RegularMarketVolume:  stock.Meta.RegularMarketVolume,
			LongName:             stock.Meta.LongName,
			ShortName:            stock.Meta.ShortName,
			ChartPreviousClose:   stock.Meta.ChartPreviousClose,
			PreviousClose:        stock.Meta.PreviousClose,
			Scale:                stock.Meta.Scale,
			PriceHint:            stock.Meta.PriceHint,
		}

		quoteMap = make([]model.StockQuote, 0, 2)

		/*slices.Reverse(stock.Timestamp)
		for index, v := range stock.Timestamp {
			if index > 1 {
				break
			}
			quoteMap = append(quoteMap, model.StockQuote{
				Timestamp: v,
				Low:       stock.Indicators.Quote[0].Low[index],
				High:      stock.Indicators.Quote[0].High[index],
				Open:      stock.Indicators.Quote[0].Open[index],
				Close:     stock.Indicators.Quote[0].Close[index],
				Volume:    stock.Indicators.Quote[0].Volume[index],
			})
		}*/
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

		resp := map[string]interface{}{
			"meta":       meta,     //股票元信息
			"indicators": quoteMap, //数据指标
		}

		return resp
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
