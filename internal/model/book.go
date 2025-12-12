package model

type BookInfo struct {
	ID           int64   `json:"id" field:"id"`
	BookKey      string  `json:"book_key" field:"book_key"`
	Title        string  `json:"title" field:"title"`
	Creator      string  `json:"creator" field:"creator"`
	Publisher    string  `json:"publisher" field:"publisher"`
	ReleaseDate  string  `json:"release_date" field:"release_date"`
	Language     string  `json:"language" field:"language"`
	Description  string  `json:"description" field:"description"`
	Cover        string  `json:"cover" field:"cover"`
	Subject      string  `json:"subject" field:"subject"`
	WordCount    int64   `json:"word_count" field:"word_count"`
	ReadingEase  float64 `json:"reading_ease" field:"reading_ease"`
	ChapterCount int64   `json:"chapter_count" field:"chapter_count"`
}
type BookChapterInfo struct {
	ID           int    `json:"id" field:"id"`
	BookKey      string `json:"book_key" field:"book_key"`
	BookID       int64  `json:"book_id" field:"book_id"`
	Title        string `json:"title" field:"title"`
	ReadURL      string `json:"read_url" field:"read_url"`
	ReadingOrder int    `json:"reading_order" field:"reading_order"`
}
