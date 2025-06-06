package model

type ModuleConfig struct {
	Id           int64  `json:"id" field:"id"`
	Name         string `json:"name" field:"name"`                   //模块名称
	DownloadUrl  string `json:"download_url" field:"download_url"`   //app下载地址
	HtmlUrl      string `json:"html_url" field:"html_url"`           //网页地址
	RedirectType int    `json:"redirect_type" field:"redirect_type"` //跳转类型 1-app  2-网页
	Weight       int    `json:"weight" field:"weight"`               //排序
	Status       int    `json:"status" field:"status"`               //状态，1-正常 2-禁用
	CreatedAt    int64  `json:"created_at" field:"created_at"`
}
