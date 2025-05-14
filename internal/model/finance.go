package model

type RecommendTicker struct {
	CompanyName string `json:"company_name"` //公司名称
	Ticker      string `json:"ticker"`       //股票代码
}
