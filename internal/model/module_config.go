package model

type ModuleConfig struct {
	Id           int64  `json:"id" field:"id"`
	Name         string `json:"name" field:"name"`                   //模块名称
	CategoryId   int64  `json:"category_id" field:"category_id"`     //模块分类
	DownloadUrl  string `json:"download_url" field:"download_url"`   //app下载地址
	HtmlUrl      string `json:"html_url" field:"html_url"`           //网页地址
	RedirectType int    `json:"redirect_type" field:"redirect_type"` //跳转类型 1-app  2-网页  3-内嵌网页  4-小程序
	//AppId        string  `json:"app_id" field:"app_id"`               //小程序appid
	Width     float64 `json:"width" field:"width"` //展示宽高
	Height    float64 `json:"height" field:"height"`
	Weight    int     `json:"weight" field:"weight"` //排序
	Status    int     `json:"-" field:"-"`           //状态，1-正常 2-禁用
	CreatedAt int64   `json:"-" field:"-"`
}

type ModuleLanguage struct {
	Id        int64  `json:"id" field:"id"`               //编号
	ModuleId  int64  `json:"module_id" field:"module_id"` //模块ID
	LangId    int64  `json:"lang_id" field:"lang_id"`     //语言ID
	Translate string `json:"translate" field:"translate"` //对应的语言翻译
	CreatedAt int64  `json:"created_at" field:"created_at"`
}

type ModuleConfigData struct {
	Id           int64   `json:"id" field:"mc.id"`
	Name         string  `json:"name" field:"mc.name"`                   //模块名称
	CategoryId   int64   `json:"category_id" field:"mc.category_id"`     //模块分类
	DownloadUrl  string  `json:"download_url" field:"mc.download_url"`   //app下载地址
	HtmlUrl      string  `json:"html_url" field:"mc.html_url"`           //网页地址
	RedirectType int     `json:"redirect_type" field:"mc.redirect_type"` //跳转类型 1-app  2-网页  3-内嵌网页  4-小程序
	Width        float64 `json:"width" field:"mc.width"`                 //展示宽高
	Height       float64 `json:"height" field:"mc.height"`
	Weight       int     `json:"weight" field:"mtd.weight"` //排序
	Status       int     `json:"-" field:"-"`               //状态，1-正常 2-禁用
	CreatedAt    int64   `json:"-" field:"-"`
}

// 模块搜索
type ModuleSearch struct {
	EngineUrl    string `json:"search_url" field:"mse.url"`              //引擎地址
	RedirectType int    `json:"redirect_type" field:"mse.redirect_type"` //跳转类型 1-浏览器  2-内嵌网页
}

// 模块信息
type ModuleConfigInfo struct {
	ModuleTemplateId string `json:"module_template_id" field:"module_template_id"` //模版id
	HtmlUrl          string `json:"html_url" field:"html_url"`                     //网页地址
	RedirectType     int    `json:"redirect_type" field:"redirect_type"`           //跳转类型 1-app  2-网页  3-内嵌网页  4-小程序
}

// 发现模块
type Discover struct {
	ModuleId int64  `json:"module_id" field:"mc.id AS module_id"` //模块ID
	Name     string `json:"name" field:"mc.name"`                 //模块名称
	HtmlUrl  string `json:"html_url" field:"mc.html_url"`         //内嵌网页URL
	Weight   int    `json:"weight" field:"mtd.weight"`            //排序
}

type TagContentTranslate struct {
	Name             string `json:"name" field:"name"`                           // 标签名称
	ContentTranslate string `json:"content_translate" field:"content_translate"` // 内容翻译
}

type TagContentAllTranslate struct {
	Name             string `json:"name" field:"tc.name"`                                         // 标签名称
	Lang             string `json:"lang" field:"l.short AS lang"`                                 // 语言
	ContentTranslate string `json:"content_translate" field:"tcl.translate AS content_translate"` // 内容翻译
}
