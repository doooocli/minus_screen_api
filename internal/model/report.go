package model

import "time"

type UserStatistics struct {
	DeviceId string `json:"device_id" field:"device_id"`
	Duration int    `json:"duration" field:"duration"` //使用时长，单位秒
	Date     int    `json:"date" field:"date"`
	Hour     int    `json:"hour" field:"hour"`
	StartAt  int64  `json:"start_at" field:"start_at"`
	EndAt    int64  `json:"end_at" field:"end_at"`
	CreateAt int64  `json:"create_at" field:"create_at"`
}

// 用户模块使用情况
type UserModuleStatistics struct {
	ModuleId  int64  `json:"module_id"`
	DeviceId  string `json:"device_id"`
	DataTime  int64  `json:"data_time"` //日期时间  yyyy-mm-dd 00:00:00 时间戳
	ClickNum  int    `json:"click_num"` //点击次数
	ReqNum    int    `json:"req_num"`   //请求次数
	CreatedAt int64  `json:"created_at" field:"created_at"`
}

// 模块使用情况
type ModuleStatistics struct {
	ModuleId int64  `json:"module_id"`
	AppId    string `json:"app_id"`
	DataTime int64  `json:"data_time"` //日期时间  yyyy-mm-dd 00:00:00 时间戳
	ClickNum int    `json:"click_num"` //点击次数
	ReqNum   int    `json:"req_num"`   //请求次数
}

type RetentionStatistics struct {
	DeviceId string `json:"device_id"`
	Start    int64  `json:"start"`
	Num      int    `json:"num"`
}

type AppBehaviorReport struct {
	Id          int64  `json:"id"`
	DataTime    int64  `json:"data_time"`    //日期时间  yyyy-mm-dd 00:00:00 时间戳
	PackageName string `json:"package_name"` //包名
	AppType     int    `json:"app_type"`     //应用类型：0-原生  1-小程序
	Behavior    int    `json:"behavior"`     //行为类型：1-安装 ， 0-卸载
	CreatedAt   int64  `json:"created_at" field:"created_at"`
}

// 用户每日应用启动记录
type UserStartupsLog struct {
	Id           int64     `json:"id"`
	DeviceId     string    `json:"device_id"`     //用户设备ID
	Channel      string    `json:"channel"`       //渠道
	AppVersion   string    `json:"app_version"`   //应用版本
	StartupCount int       `json:"startup_count"` //用户启动次数
	UseDuration  int       `json:"use_duration"`  //用户使用时长(秒)
	RecordDate   time.Time `json:"record_date"`   //记录日期
}

// 负一屏使用时长统计分析
type UseDurationAnalysis struct {
	Id           int64  `json:"id"`
	DataTime     int64  `json:"data_time"`     //日期时间  yyyy-mm-dd 00:00:00 时间戳
	Month        int    `json:"month"`         //月份
	Week         int    `json:"week"`          //第几周
	Channel      string `json:"channel"`       //渠道
	AppVersion   string `json:"app_version"`   //应用版本
	DurationType int    `json:"duration_type"` //时长类型（秒） <3  <10  <30  <60  <180  <600  <1800  >1800
	ActiveNum    int    `json:"active_num"`    //启动次数
}

type RetentionUser struct {
	RepTime    int64  `json:"rep_time" field:"rep_time"`
	Version    string `json:"version" field:"app_version_name"`
	Channel    string `json:"channel" field:"ch"`
	ReportTime int64  `json:"report_time" field:"-"`
}
