package model

type AppInfo struct {
	Id             int64   `json:"id" field:"id"`
	AppId          string  `json:"app_id" field:"app_id"`
	Weight         int64   `json:"weight" field:"weight"`
	Name           string  `json:"name" field:"name"`
	Icon           string  `json:"icon" field:"icon"`
	Provider       string  `json:"provider" field:"provider"`
	AppShot        string  `json:"app_shot" field:"app_shot"`
	AppDetail      string  `json:"app_detail" field:"app_detail"`
	Version        string  `json:"version" field:"version"`
	SysVerRequire  string  `json:"sys_ver_require" field:"sys_ver_require"`
	AgeRequire     string  `json:"age_require" field:"age_require"`
	CreateTime     int64   `json:"create_time" field:"create_time"`
	UpdateTime     int64   `json:"update_time" field:"update_time"`
	Downloads      int64   `json:"downloads" field:"downloads"`
	AppUpdateTime  int64   `json:"app_update_time" field:"app_update_time"`
	AppPublishTime int64   `json:"app_publish_time" field:"app_publish_time"`
	Size           int64   `json:"size" field:"size"`
	Score          float64 `json:"score" field:"score"`
	Link           string  `json:"link" field:"link"`
	//MajorCategory  int64   `json:"major_category" field:"major_category"`
	AppCategory string `json:"app_category" field:"app_category"`
	Language    string `json:"language" field:"language"`
	TopType     int64  `json:"top_type" field:"top_type"`
	Deleted     int64  `json:"deleted" field:"deleted"`
	Status      int64  `json:"status" field:"status"`
	Marks       string `json:"marks" field:"marks"`
}

type HotAppInfoData struct {
	Id        int64   `json:"-" field:"id"`
	AppId     string  `json:"appid" field:"app_id"`
	Weight    int64   `json:"-" field:"weight"`
	Rank      int64   `json:"rank" field:"-"`
	Name      string  `json:"name" field:"name"`
	Icon      string  `json:"icon" field:"icon"`
	Downloads int64   `json:"downloads" field:"downloads"`
	Score     float64 `json:"score" field:"score"`
	AppSource int64   `json:"-" field:"app_source"`
	Link      string  `json:"link" field:"link"`
	Size      int64   `json:"size" field:"size"`
	Md5       string  `json:"md5" field:"file_md5"`
	TopType   int64   `json:"-" field:"top_type"`
	Deleted   int64   `json:"-" field:"deleted"`
}

type HotAppInfoTData struct {
	AppId     string  `json:"appid" field:"ai.app_id"`
	Weight    int64   `json:"-" field:"mtd.weight"`
	Rank      int64   `json:"rank" field:"-"`
	Name      string  `json:"name" field:"ai.name"`
	Icon      string  `json:"icon" field:"ai.icon"`
	Downloads int64   `json:"downloads" field:"ai.downloads"`
	Score     float64 `json:"score" field:"ai.score"`
	AppSource int64   `json:"-" field:"ai.app_source"`
	Link      string  `json:"link" field:"ai.link"`
	Size      int64   `json:"size" field:"ai.size"`
	Md5       string  `json:"md5" field:"ai.file_md5"`
}

type MajorCate struct {
	Id   int64  `json:"id" field:"id"`
	Name string `json:"name" field:"name"`
}
