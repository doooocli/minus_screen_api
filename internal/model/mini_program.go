package model

type MiniProgram struct {
	Id       int64   `json:"id" field:"id"`
	Name     string  `json:"name" field:"name"`           //名称
	AppId    string  `json:"app_id" field:"app_id"`       //appid
	Icon     string  `json:"icon" field:"icon"`           //图标地址
	Download string  `json:"download" field:"download"`   //下载地址
	PackSize float64 `json:"pack_size" field:"pack_size"` //包大小 单位B
	PackMd5  string  `json:"pack_md5" field:"pack_md5"`   //文件MD5
	Weight   int     `json:"weight" field:"weight"`       //排序
	//Recommend int     `json:"recommend" field:"recommend"` //是否推荐 1-是 2-否
	//Status    int     `json:"status" field:"status"`       // 1-正常 2-禁用
	//CreatedAt int64   `json:"created_at" field:"created_at"`
	//UpdatedAt int64   `json:"updated_at" field:"updated_at"`
}

type MiniProgramTData struct {
	Id       int64   `json:"id" field:"mpl.id"`
	Name     string  `json:"name" field:"mpl.name"`           //名称
	AppId    string  `json:"app_id" field:"mpl.app_id"`       //appid
	Icon     string  `json:"icon" field:"mpl.icon"`           //图标地址
	Download string  `json:"download" field:"mpl.download"`   //下载地址
	PackSize float64 `json:"pack_size" field:"mpl.pack_size"` //包大小 单位B
	PackMd5  string  `json:"pack_md5" field:"mpl.pack_md5"`   //文件MD5
	Weight   int     `json:"weight" field:"mtd.weight"`       //排序
	//Recommend int     `json:"recommend" field:"recommend"` //是否推荐 1-是 2-否
	//Status    int     `json:"status" field:"status"`       // 1-正常 2-禁用
	//CreatedAt int64   `json:"created_at" field:"created_at"`
	//UpdatedAt int64   `json:"updated_at" field:"updated_at"`
}
