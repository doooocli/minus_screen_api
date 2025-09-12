package model

type ViewpagerTData struct {
	Name     string `json:"name" field:"v.name"`
	Link     string `json:"link" field:"v.link"`
	JumpLink string `json:"jump_link" field:"v.jump_link"`
	Weight   int64  `json:"weight" field:"mtd.weight"`
}
