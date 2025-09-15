package model

type NewsData struct {
	Id          int64  `json:"id" field:"n.id"`
	Cover       string `json:"cover" field:"n.cover"`
	Title       string `json:"title" field:"n.title"`
	Description string `json:"description" field:"n.description"`
	Content     string `json:"content" field:"n.content"`
	Link        string `json:"link" field:"n.link"`
	Views       int64  `json:"views" field:"-"`
	Published   int64  `json:"published" field:"n.published"`
}

type NewsSource struct {
	Id       int64  `json:"source_id" field:"id"`
	Category string `json:"name" field:"category"`
}

/******* V1接口 *******/
//资讯模板数据
type NewsTData struct {
	Id          int64  `json:"id" field:"n.id"`
	Cover       string `json:"cover" field:"n.cover"`
	Title       string `json:"title" field:"n.title"`
	Description string `json:"description" field:"n.description"`
	Content     string `json:"content" field:"n.content"`
	Link        string `json:"link" field:"n.link"`
	Views       int64  `json:"views" field:"-"`
	Published   int64  `json:"published" field:"n.published"`
}

// 资讯分类模板数据
type NewsSourceTData struct {
	Id       int64  `json:"source_id" field:"ns.id"`
	Category string `json:"name" field:"ns.category"`
	Weight   int64  `json:"weight" field:"mtd.weight"`
}
