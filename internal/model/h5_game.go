package model

type H5Game struct {
	Id     int64  `json:"id" field:"id"`
	Name   string `json:"name" field:"name"` //名称
	Icon   string `json:"icon" field:"icon"` //图标地址
	Url    string `json:"url" field:"url"`   //链接地址
	Weight int    `json:"weight" field:"weight"`
	Status int    `json:"status" field:"status"` // 1-正常 2-禁用
	//CreatedAt int64  `json:"created_at" field:"created_at"`
}

type GameTData struct {
	Id     int64  `json:"id" field:"hl.id"`
	Name   string `json:"name" field:"hl.name"` //名称
	Icon   string `json:"icon" field:"hl.icon"` //图标地址
	Url    string `json:"url" field:"hl.url"`   //链接地址
	Weight int64  `json:"weight" field:"mtd.weight"`
	//CreatedAt int64  `json:"created_at" field:"created_at"`
}
