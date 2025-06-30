package model

type DeviceInfoClient struct {
	Uuid           string `json:"uuid"`             //UUID
	GoogleAdid     string `json:"google_adid"`      //google AD id
	DeviceId       string `json:"device_id"`        //设备ID
	DeviceBrand    string `json:"dev_brand"`        //品牌
	DeviceModel    string `json:"dev_model"`        //设备型号
	SysVersion     string `json:"sys_version"`      //系统版本
	BaseSysVersion string `json:"base_sys_version"` //基础系统版本
	DevScreenSize  string `json:"dev_screen_size"`  //屏幕尺寸
	UserRegion     string `json:"user_region"`      //用户地区
	AppVersionCode string `json:"app_version_code"` //app版本code
	AppVersionName string `json:"app_version_name"` //app版本号
	PackageName    string `json:"package_name"`     //包名
	Ch             string `json:"ch"`               //渠道
	ZCh            string `json:"zch"`              //子渠道
}

type DeviceInfo struct {
	Id             int64  `json:"id" field:"id"`
	Uuid           string `json:"uuid" field:"uuid"`
	GoogleAdid     string `json:"google_adid" field:"google_adid"`
	DeviceId       string `json:"device_id" field:"dev_id"`
	DeviceBrand    string `json:"dev_brand" field:"dev_brand"`               //品牌
	DeviceModel    string `json:"dev_model" field:"dev_model"`               //设备型号
	SysVersion     string `json:"sys_version" field:"sys_version"`           //系统版本
	BaseSysVersion string `json:"base_sys_version" field:"base_sys_version"` //基础系统版本
	DevScreenSize  string `json:"dev_screen_size" field:"dev_screen_size"`   //屏幕尺寸
	UserRegion     string `json:"user_region" field:"user_region"`           //用户地区
	RepTime        string `json:"rep_time" field:"rep_time"`                 //上报时间
	AppVersionCode string `json:"app_version_code" field:"app_version_code"`
	AppVersionName string `json:"app_version_name" field:"app_version_name"`
	PackageName    string `json:"package_name" field:"package_name"`
	Ch             string `json:"ch" filed:"ch"`
	ZCh            string `json:"zch" field:"zch"`
}

type ErrInfoClient struct {
	EId      string `json:"eid"`
	DeviceId string `json:"device_id"`
	DataTime string `json:"data_time"` //报错日期时间  yyyy-mm-dd 00:00:00 时间戳
	ErrType  string `json:"err_type"`  //错误类型
	ErrInfo  string `json:"err_info"`
}

type ErrInfo struct {
	Id       int64  `json:"id" field:"id"`
	EId      string `json:"eid" field:"eid"`
	DeviceId string `json:"device_id" field:"dev_id"`
	RepTime  string `json:"rep_time" field:"rep_time"` //上报时间 ，日期时间  yyyy-mm-dd 00:00:00 时间戳
	DataTime string `json:"data_time" field:"data_time"`
	ErrType  string `json:"err_type" field:"err_type"` //错误类型
	ErrInfo  string `json:"err_info" field:"err_info"`
}
