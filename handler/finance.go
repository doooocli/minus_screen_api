package handler

import (
	"go.manyji.com/lib/config"
	"go.manyji.com/lib/log"
	"go.manyji.com/lib/util/errors"
	"minus_screen_api/internal/model"
	"minus_screen_api/internal/server"
	"minus_screen_api/pkg/errorMsg"
	"minus_screen_api/pkg/yfinance"
	"time"
)

var (
	proxyUrl = *config.String("yf.proxy", "", "代理 url")
)

type FinanceHandler struct {
}

// 推荐股票列表
func (h *FinanceHandler) GetRecommendTickers(ctx *server.Context) (interface{}, error) {

	tickers := []string{"AAPL", "GOOG", "MSFT", "AMZN"}
	companyName := []string{"APPLE", "GOOGLE", "MICROSOFT", "AMAZON"}

	list := make([]model.RecommendTicker, 0, len(tickers))

	for index := range tickers {
		list = append(list, model.RecommendTicker{
			CompanyName: companyName[index],
			Ticker:      tickers[index],
		})
	}

	return map[string]interface{}{
		"list": list,
	}, nil
}

// 某股票当天实时数据
func (h *FinanceHandler) GetFinanceLiveInfo(ctx *server.Context) (interface{}, error) {

	dateTime := time.Now().Format("2006-01-02")
	ctx.Args.Add("start", dateTime)
	ctx.Args.Add("end", dateTime)

	stock, err := h.getFinanceData(ctx, "1m")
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

// 某股票某段时间内的数据
func (h *FinanceHandler) GetFinanceList(ctx *server.Context) (interface{}, error) {

	stock, err := h.getFinanceData(ctx, "1d")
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

func (h *FinanceHandler) getFinanceData(ctx *server.Context, internal string) (*yfinance.Stock, error) {
	var (
		startDate, endDate time.Time
		err                error

		ticker string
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

	ticker = ctx.Args.Get("ticker")
	if len(ticker) == 0 {
		log.Err("股票代码参数缺失", ticker, internal)
		return nil, errors.New(errorMsg.DataError)
	}

	stock, err := reqYfinance(ticker, startDate.Unix(), endDate.Unix()+86400, internal, proxyUrl)
	if err != nil {
		log.Err("getFinanceData reqYfinance err", start, end, ticker, internal, err)
	}

	return stock, nil
}

func reqYfinance(ticker string, start, end int64, internal, proxyUrl string) (*yfinance.Stock, error) {
	return yfinance.GetStock(ticker, start, end, internal, proxyUrl)
}
