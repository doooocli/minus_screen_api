package errorMsg

const (
	//服务器相关错误集
	UnknownError  = "UnknownError"
	RequestFailed = "RequestFailed"

	//API请求错误集（400x）
	APINotFound        = "APINotFound"
	ParamError         = "ParamError"
	NotLogin           = "NotLogin"
	UserTypeError      = "UserTypeError"
	NotHavePermissions = "NotHavePermissions"
	SigTimeExpired     = "SigTimeExpired"
	ImageCodeError     = "ImageCodeError"
	MaxNumImage        = "MaxNumImage"
	Frequently         = "Frequently"

	//服务器相关错误集（500x）
	ServerInternalError = "ServerInternalError"
	ServerNotAvailable  = "ServerNotAvailable"
	DataError           = "DataError"
	ServerBusyness      = "ServerBusyness"

	RecordNotFound            = "RecordNotFound"
	UserNotExists             = "UserNotExists"
	SheetNameIsExists         = "SheetNameIsExists"
	SheetNotExists            = "SheetNotExists"
	ReverbNoiseNumOutOfBounds = "ReverbNoiseNumOutOfBounds"
)

var apiErr = map[string]int{
	//服务器相关错误集
	"UnknownError":  4100,
	"RequestFailed": 4101,

	//API请求错误集（400x）
	"APINotFound":        4001,
	"ParamError":         4002,
	"NotLogin":           4003,
	"UserTypeError":      4004,
	"NotHavePermissions": 4005,
	"SigTimeExpired":     4006,
	"ImageCodeError":     4007,

	//服务器相关错误集（500x）
	"ServerInternalError": 5000,
	"ServerNotAvailable":  5001,
	"ServerBusyness":      5002,

	"RecordNotFound":            10081,
	"UserNotExists":             10082,
	"DeviceIdNotFound":          10083,
	"SheetNameIsExists":         10084,
	"SheetNotExists":            10085,
	"ReverbNoiseNumOutOfBounds": 10086,
}

var apiNameErr = map[string]string{
	"APINotFound":        "API方法有误",
	"ParamError":         "参数有误",
	"NotLogin":           "用户未登录",
	"UserTypeError":      "用户类型有误",
	"NotHavePermissions": "无此权限",
	"SigTimeExpired":     "签名过期",
	"CheckSigFailed":     "签名验证有误",
	"TokenError":         "token有误",
	"ImageCodeError":     "验证码有误",

	"ServerInternalError":       "服务器内部错误",
	"ServerNotAvailable":        "服务不可用",
	"ServerBusyness":            "服务器繁忙,请稍后重试",
	"RecordNotFound":            "记录不存在",
	"UserNotExists":             "用户已存在",
	"DeviceIdNotFound":          "缺失设备ID",
	"SheetNameIsExists":         "歌单名字不能重复",
	"SheetNotExists":            "歌单不存在",
	"ReverbNoiseNumOutOfBounds": "混响数量不大于7",
}

func SetApiErrCode(errs map[string]int) {
	for e, c := range errs {
		apiErr[e] = c
	}
}
func SetApiErrName(errs map[string]string) {
	for e, c := range errs {
		apiNameErr[e] = c
	}
}
func GetErrCode(err string) int {
	if val, ok := apiErr[err]; ok {
		return val
	}
	return 4000
}

func GetErrTipName(err string) string {
	if val, ok := apiNameErr[err]; ok {
		return val
	}
	return err
}
