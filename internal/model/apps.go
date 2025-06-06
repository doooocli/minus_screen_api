package model

type AppInfo struct {
	Id             int64   `json:"id" field:"id"`
	AppId          string  `json:"appid" field:"app_id"`
	Weight         int64   `json:"weight" field:"weight"`
	Name           string  `json:"name" field:"name"`
	Icon           string  `json:"icon" field:"icon"`
	Provider       string  `json:"provider" field:"provider"`
	AppShot        string  `json:"appShot" field:"app_shot"`
	AppDetail      string  `json:"appDetail" field:"app_detail"`
	Version        string  `json:"version" field:"version"`
	SysVerRequire  string  `json:"sysVerRequire" field:"sys_ver_require"`
	AgeRequire     string  `json:"ageRequire" field:"age_require"`
	CreateTime     int64   `json:"createTime" field:"create_time"`
	UpdateTime     int64   `json:"updateTime" field:"update_time"`
	Downloads      int64   `json:"downloads" field:"downloads"`
	AppUpdateTime  int64   `json:"appUpdateTime" field:"app_update_time"`
	AppPublishTime int64   `json:"appPublishTime" field:"app_publish_time"`
	Size           int64   `json:"size" field:"size"`
	Score          float64 `json:"score" field:"score"`
	Link           string  `json:"link" field:"link"`
	MajorCategory  int64   `json:"majorCategory" field:"major_category"`
	SmallCategory  string  `json:"smallCategory" field:"small_category"`
	Language       string  `json:"language" field:"language"`
	TopType        int64   `json:"topType" field:"top_type"`
	Marks          string  `json:"marks" field:"marks"`
}

type HotAppInfoData struct {
	Id            int64   `json:"id" field:"id"`
	AppId         string  `json:"appid" field:"app_id"`
	Weight        int64   `json:"-" field:"weight"`
	Rank          int64   `json:"rank" field:"-"`
	Name          string  `json:"name" field:"name"`
	Icon          string  `json:"icon" field:"icon"`
	Downloads     int64   `json:"downloads" field:"downloads"`
	Score         float64 `json:"score" field:"score"`
	Link          string  `json:"link" field:"link"`
	MajorCategory int64   `json:"majorCategory" field:"major_category"`
	TopType       int64   `json:"topType" field:"top_type"`
	Deleted       int64   `json:"deleted" field:"deleted"`
}
