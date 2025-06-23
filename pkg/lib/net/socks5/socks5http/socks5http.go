package socks5http

import (
	"io"
	"minus_screen_report/pkg/lib/net/socks5"
	"net/http"
	"net/url"
)

func NewClient(proxy *socks5.Proxy) *http.Client {
	return &http.Client{Transport: &http.Transport{Proxy: http.ProxyURL(proxy.Url())}}
}

func Get(proxy *socks5.Proxy, url string) (resp *http.Response, err error) {
	return NewClient(proxy).Get(url)
}

func Post(proxy *socks5.Proxy, url string, contentType string, body io.Reader) (resp *http.Response, err error) {
	return NewClient(proxy).Post(url, contentType, body)
}

func PostForm(proxy *socks5.Proxy, url string, data url.Values) (resp *http.Response, err error) {
	return NewClient(proxy).PostForm(url, data)
}
