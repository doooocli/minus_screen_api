package model

type UserStatistics struct {
	DeviceId string `json:"device_id"`
	DataTime int64  `json:"data_time"` //日期时间  yyyy-mm-dd 00:00:00 时间戳
	OpenNum  int    `json:"open_num"`  //打开次数
	Duration int    `json:"duration"`  //使用时长，单位秒
	//其他字段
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
	ModuleId int64 `json:"module_id"`
	DataTime int64 `json:"data_time"` //日期时间  yyyy-mm-dd 00:00:00 时间戳
	ClickNum int   `json:"click_num"` //点击次数
	ReqNum   int   `json:"req_num"`   //请求次数
}
