package model

type NewsData struct {
	Id          int64  `json:"id" field:"id"`
	Cover       string `json:"cover" field:"cover"`
	Title       string `json:"title" field:"title"`
	Description string `json:"description" field:"description"`
	Content     string `json:"content" field:"content"`
	Link        string `json:"link" field:"link"`
	Views       int64  `json:"views" field:"views"`
	Published   int64  `json:"published" field:"published"`
}

type NewsSource struct {
	Id       int64  `json:"source_id" field:"id"`
	Category string `json:"name" field:"category"`
}
