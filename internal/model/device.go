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
	DeviceCpuInfo  string `json:"device_cpu_info"`  // 设备CPU信息
	DeviceMemInfo  string `json:"device_mem_info"`  // 设备内存信息
}

type DeviceInfo struct {
	Id                int64  `json:"-" field:"id"`
	DeviceId          string `json:"-" field:"dev_id"`
	RepTime           int64  `json:"-" field:"rep_time"` //上报时间
	Uuid              string `json:"uuid" field:"uuid"`
	GoogleAdid        string `json:"google_adid" field:"google_adid"`
	DeviceBrand       string `json:"dev_brand" field:"dev_brand"`                     //品牌
	DeviceModel       string `json:"dev_model" field:"dev_model"`                     //设备型号
	SysVersion        string `json:"sys_version" field:"sys_version"`                 //系统版本
	AndroidSysVersion string `json:"android_sys_version" field:"android_sys_version"` //Android系统版本
	SDKVersion        string `json:"sdk_version" field:"sdk_version"`                 //SDK版本
	DevScreenSize     string `json:"dev_screen_size" field:"dev_screen_size"`         //屏幕尺寸
	UserRegion        string `json:"user_region" field:"-"`                           //用户地址
	UserCountry       string `json:"country" field:"user_country"`                    //用户国家
	UserProvince      string `json:"province" field:"user_province"`                  //用户省份
	UserCity          string `json:"city" field:"user_city"`                          //用户城市
	UserArea          string `json:"area" field:"user_area"`                          //用户地区
	AppVersionCode    string `json:"app_version_code" field:"app_version_code"`
	AppVersionName    string `json:"app_version_name" field:"app_version_name"`
	PackageName       string `json:"package_name" field:"package_name"`
	Ch                string `json:"ch" field:"ch"`
	ZCh               string `json:"zch" field:"zch"`
	DeviceCpuInfo     string `json:"device_cpu_info" field:"dev_cpu"` // 设备CPU信息
	DeviceMemInfo     string `json:"device_mem_info" field:"dev_mem"` // 设备内存信息
}

type ErrInfo struct {
	Id        int64  `json:"-" field:"id"`
	DeviceId  string `json:"-" field:"dev_id"`
	RepTime   int64  `json:"-" field:"rep_time"`                //上报时间 ，日期时间  yyyy-mm-dd 00:00:00 时间戳
	ErrTime   int64  `json:"err_time" field:"err_time"`         //报错时间
	ErrClass  string `json:"err_class" field:"err_class"`       //报错类名
	ErrMethod string `json:"err_method" field:"err_method"`     //报错方法名
	ErrFun    string `json:"err_function" field:"err_function"` //报错函数名
	ErrType   string `json:"err_type" field:"err_type"`         //错误类型
	ErrInfo   string `json:"err_info" field:"err_info"`         //报错信息
}

type ErrData struct {
	ErrTime   string `json:"err_time" field:"err_time"`         //报错时间
	ErrClass  string `json:"err_class" field:"err_class"`       //报错类名
	ErrMethod string `json:"err_method" field:"err_method"`     //报错方法名
	ErrFun    string `json:"err_function" field:"err_function"` //报错函数名
	ErrType   string `json:"err_type" field:"err_type"`         //错误类型
	ErrInfo   string `json:"err_info" field:"err_info"`         //报错信息
}
