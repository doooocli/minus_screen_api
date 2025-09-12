package model

type ViewpagerTData struct {
	Name   string `json:"name" field:"v.name"`
	Link   string `json:"link" field:"v.link"`
	Weight int64  `json:"-" field:"mtd.weight"`
}
