package handler

import (
	"fmt"
	"go.manyji.com/lib/config"
	libcom "minus_screen_api/internal/server/com"
	"net/http"
	"net/url"
)

var (
	CDNURL = *config.String("apps.domain", "", "apps domain")
)

func parseUrlData(urlFileds []string, tableFileds []string, q libcom.ReqArgs) ([]string, []interface{}) {
	var (
		filedKeys  []string
		filedValue []interface{}
	)
	for index, filed := range urlFileds {
		value := q.Get(filed)
		if value != "" && value != "-1" {
			filedKeys = append(filedKeys, tableFileds[index])
			filedValue = append(filedValue, value)
		}
	}
	return filedKeys, filedValue
}

func doRequest(reqUrl, proxyUrl string, params url.Values) (*http.Response, error) {

	var (
		client    *http.Client
		transport *http.Transport
	)

	reqURL, err := url.Parse(reqUrl)
	if err != nil {
		return nil, err
	}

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
	request.Header.Set("Host", reqURL.Host)

	// 发起一个 HTTP 请求
	return client.Do(request)
}
