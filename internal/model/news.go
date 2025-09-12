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

type NewsSource struct {
	Id       int64  `json:"source_id" field:"id"`
	Category string `json:"name" field:"category"`
}
