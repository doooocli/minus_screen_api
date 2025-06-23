package handler

var (
	//mq队列key
	ScreenReportApiMq = "screenReportApi"

	// 上报事件 action
	ModuleAction      = "ModuleReport"      //模块
	UserAction        = "UserReport"        //用户
	DeviceAction      = "DeviceReport"      //设备
	PerformanceAction = "PerformanceReport" //运行表现，系统性能
)

type ReportApiBaseData struct {
	Action   string `json:"action"`
	DeviceId string `json:"device_id"`
	Time     int64  `json:"time"`
	Data     string `json:"data"`
}

func DoReportApiData(t *ReportApiBaseData) {
	switch t.Action {

	case ModuleAction: //模块与内容交互统计
		ModuleReport(t)
		break
	case UserAction: //用户行为统计
		UserReport(t)
		break
	case DeviceAction: //机型与设备分布统计
		DeviceReport(t)
		break
	case PerformanceAction: //系统性能 & 稳定性统计
		PerformanceReport(t)
		break
	}
}
