package yfinance

import (
	"encoding/json"
	"errors"
	"fmt"
	"go.manyji.com/lib/log"
	"io"
	"minus_screen_api/pkg/errorMsg"
	"net/http"
	"net/url"
)

const (
	//yahooFinanceAPI = "https://query2.finance.yahoo.com/v8/finance/chart/{{.Symbol}}?range={{.Range}}&includePrePost=false&interval={{.Interval}}&corsDomain=finance.yahoo.com&.tsrc=finance"
	yahooFinanceBaseUrl = "https://query2.finance.yahoo.com"
	yahooFinanceAPI     = "https://query2.finance.yahoo.com/v8/finance/chart"
	searchUrl           = yahooFinanceBaseUrl + "/v1/finance/search"
)

var (
	// DebugLogging enables verbose output from the yf package when set to true.
	DebugLogging = false
)

// GetStock returns stock details for a particular symbol from the Yahoo Finance API.
func GetStock(symbol string, startDate, endDate int64, interval, proxyUrl string) (*Stock, error) {
	resp, err := doRequest(symbol, startDate, endDate, interval, proxyUrl)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != 200 {
		info, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("unexpected StatusCode: %d %v", resp.StatusCode, string(info))
	}

	var target struct {
		Chart struct {
			Result []Stock
		}
	}
	if err = json.NewDecoder(resp.Body).Decode(&target); err != nil {
		log.Err("GetStock NewDecoder", err.Error())
		return nil, errors.New(errorMsg.ServerInternalError)
	}

	if len(target.Chart.Result) != 1 {
		return nil, fmt.Errorf("Unexpected response, %d results returned, API change must have occurred", len(target.Chart.Result))
	}

	return &target.Chart.Result[0], nil
}

func doRequest(symbol string, startDate, endDate int64, interval, proxyUrl string) (*http.Response, error) {

	var (
		client    *http.Client
		transport *http.Transport
	)

	if len(proxyUrl) > 0 && proxyUrl != "" {
		// 代理服务器的地址
		proxyURL, err := url.Parse(proxyUrl)
		if err != nil {
			return nil, err
		}

		// 创建一个自定义的 Transport，并设置 Proxy
		transport = &http.Transport{
			Proxy: http.ProxyURL(proxyURL),
		}

		//// 创建一个新的 HTTP 客户端，使用自定义的 Transport
		client = &http.Client{
			Transport: transport,
		}
	} else {
		client = &http.Client{}
	}

	params := url.Values{}
	params.Set("events", "div,splits,capitalGains")
	params.Set("includePrePost", "False")
	params.Set("interval", interval)
	if startDate != 0 {
		params.Set("period1", fmt.Sprintf("%v", startDate))
	}
	if endDate != 0 {
		params.Set("period2", fmt.Sprintf("%v", endDate))
	}
	encode := params.Encode()

	reqUrl := fmt.Sprintf("%v/%v?%v", yahooFinanceAPI, symbol, encode)
	request, err := http.NewRequest(http.MethodGet, reqUrl, nil)
	if err != nil {
		return nil, err
	}

	request.Header.Set("Accept", "application/json")
	request.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/136.0.0.0 Safari/537.36")
	request.Header.Set("Cache-Control", "no-cache")
	request.Header.Set("Host", "query2.finance.yahoo.com")

	// 发起一个 HTTP 请求
	return client.Do(request)
}

func doRequestV2(reqUrl, proxyUrl string, params url.Values) (*http.Response, error) {

	var (
		client    *http.Client
		transport *http.Transport
	)

	if len(proxyUrl) > 0 && proxyUrl != "" {
		// 代理服务器的地址
		proxyURL, err := url.Parse(proxyUrl)
		if err != nil {
			return nil, err
		}

		// 创建一个自定义的 Transport，并设置 Proxy
		transport = &http.Transport{
			Proxy: http.ProxyURL(proxyURL),
		}

		//// 创建一个新的 HTTP 客户端，使用自定义的 Transport
		client = &http.Client{
			Transport: transport,
		}
	} else {
		client = &http.Client{}
	}

	encode := params.Encode()

	reqUrl = fmt.Sprintf("%v?%v", reqUrl, encode)
	request, err := http.NewRequest(http.MethodGet, reqUrl, nil)
	if err != nil {
		return nil, err
	}

	request.Header.Set("Accept", "application/json")
	request.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/136.0.0.0 Safari/537.36")
	request.Header.Set("Cache-Control", "no-cache")
	request.Header.Set("Host", "query2.finance.yahoo.com")

	// 发起一个 HTTP 请求
	return client.Do(request)
}

func SearchTicker(company, proxyUrl string) (*Search, error) {

	params := url.Values{}
	params.Set("q", company)
	params.Set("quotesCount", "8")
	params.Set("enableFuzzyQuery", "true")
	params.Set("newsCount", "8")
	params.Set("quotesQueryId", "tss_match_phrase_query")
	params.Set("newsQueryId", "news_cie_vespa")
	params.Set("listsCount", "8")
	params.Set("enableCb", "true")
	params.Set("enableNavLinks", "false")
	params.Set("enableResearchReports", "false")
	params.Set("enableCulturalAssets", "false")
	params.Set("recommendedCount", "8")

	result, err := doRequestV2(searchUrl, proxyUrl, params)
	if err != nil {
		log.Err("SearchTicker doRequestV2", err.Error())
		return nil, err
	}
	defer result.Body.Close()

	if result.StatusCode != 200 {
		info, _ := io.ReadAll(result.Body)
		return nil, fmt.Errorf("%v Unexpected StatusCode: %d %v", searchUrl, result.StatusCode, string(info))
	}

	var target Search
	if err = json.NewDecoder(result.Body).Decode(&target); err != nil {
		log.Err("SearchTicker NewDecoder", err.Error())
		return nil, errors.New(errorMsg.ServerInternalError)
	}
	return &target, nil
}

func debug(str string) {
	if !DebugLogging {
		return
	}

	fmt.Println(str)
}
