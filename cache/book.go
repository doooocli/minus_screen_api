package cache

import (
	"fmt"
	"go.manyji.com/lib/formatStruct"
	"go.manyji.com/lib/json"
	"go.manyji.com/lib/log"
	"math/rand"
	"minus_screen_api/internal/db"
	"minus_screen_api/internal/model"
	"sync/atomic"
	"time"
)

// 缓存自动刷新间隔
const refreshInterval = 1 * time.Hour

var bookCache atomic.Value

type BookCache struct {
	AllBooks      []*model.BookInfo                  // 所有书籍
	BooksMap      map[int64]*model.BookInfo          // 所有书籍map
	CategoryBooks map[string][]*model.BookInfo       // 分类下的书籍
	Chapters      map[int64][]*model.BookChapterInfo // 所有章节
	Category      []string                           // 所有分类
	Rankings      []*model.BookInfo                  // 排行榜
}

func (b *BookCache) setRankings() {
	b.Rankings = RandomPick(b.AllBooks, 10)
}

func GetBookCache() *BookCache {
	return bookCache.Load().(*BookCache)
}

func init() {
	bookCache.Store(&BookCache{
		AllBooks:      []*model.BookInfo{},
		BooksMap:      make(map[int64]*model.BookInfo),
		CategoryBooks: make(map[string][]*model.BookInfo),
		Chapters:      make(map[int64][]*model.BookChapterInfo),
		Category:      []string{},
		Rankings:      []*model.BookInfo{},
	})
	db.AfterDbOpen(func() {
		go startBookCacheRefresher()
	})
}

func startBookCacheRefresher() {
	ticker := time.NewTicker(refreshInterval)
	defer ticker.Stop()
	for {
		loadBooks()
		<-ticker.C
	}
}

func loadBooks() {
	querySql := "SELECT " + formatStruct.ParseStructFields(&model.BookInfo{}).ColsToString() + " from book left join (select book_id, COUNT(*) AS chapter_count from book_chapter where status =1 group by book_id) c on book.id = c.book_id where book.status = 1 ORDER BY id DESC"
	row, err := db.DB().Query(querySql)
	if err != nil {
		log.Err(fmt.Sprintf("loadBooks %+v %+v", querySql, err))
		return
	}
	defer row.Close()
	var all []*model.BookInfo
	bookMap := make(map[int64]*model.BookInfo)
	categoryMap := make(map[string][]*model.BookInfo)
	for row.Next() {
		book := &model.BookInfo{}
		err = row.Scan(formatStruct.ParseStructFields(book).GetPtrs()...)
		if err != nil {
			log.Err(fmt.Sprintf("loadBooks %+v %+v", querySql, err))
			return
		}
		for _, v := range toStringSlice(book.Subject) {
			categoryMap[v] = append(categoryMap[v], book)
		}
		bookMap[book.ID] = book
		all = append(all, book)
	}

	// 更新缓存
	bc := &BookCache{
		AllBooks:      all,                  // 所有书籍
		BooksMap:      bookMap,              // 所有书籍map
		CategoryBooks: categoryMap,          // 分类下的书籍
		Chapters:      loadChapters(),       // 章节
		Category:      loadUniqueSubjects(), // 分类
	}
	bc.setRankings() // 设置排行榜
	bookCache.Store(bc)
	log.Info("loadBooks cache success")
}

func loadUniqueSubjects() []string {
	rows, err := db.DB().Query("SELECT subject FROM book WHERE status=1")
	if err != nil {
		return []string{}
	}
	defer rows.Close()
	m := make(map[string]struct{})
	var result []string
	for rows.Next() {
		var subjectJSON string
		if err := rows.Scan(&subjectJSON); err != nil {
			continue
		}
		// subjectJSON 是一个 JSON 数组字符串，例如 ["aaa","bbb"]
		subjects := toStringSlice(subjectJSON)
		for _, s := range subjects {
			if _, ok := m[s]; !ok {
				m[s] = struct{}{}
				result = append(result, s)
			}
		}
	}
	return result
}

func loadChapters() map[int64][]*model.BookChapterInfo {
	result := make(map[int64][]*model.BookChapterInfo)
	querySql := "SELECT " +
		formatStruct.ParseStructFields(&model.BookChapterInfo{}).ColsToString() +
		" FROM book_chapter WHERE status = 1 ORDER BY reading_order"

	rows, err := db.DB().Query(querySql)
	if err != nil {
		log.Err(fmt.Sprintf("loadChapters query err: %s | %v", querySql, err))
		return result
	}
	defer rows.Close()

	for rows.Next() {
		chapter := &model.BookChapterInfo{}
		err = rows.Scan(formatStruct.ParseStructFields(chapter).GetPtrs()...)
		if err != nil {
			log.Err(fmt.Sprintf("loadChapters scan err: %v", err))
			return result
		}
		result[chapter.BookID] = append(result[chapter.BookID], chapter)
	}
	return result
}

func toStringSlice(subject string) []string {
	var arr []string
	if err := json.Unmarshal([]byte(subject), &arr); err != nil {
		log.Err(err.Error(), subject)
	}
	return arr
}

func RandomPick[T any](src []T, n int) []T {
	if n >= len(src) {
		return src
	}
	r := rand.New(rand.NewSource(time.Now().UnixNano()))
	// 拷贝一份，避免修改原切片
	dst := make([]T, len(src))
	copy(dst, src)
	r.Shuffle(len(dst), func(i, j int) {
		dst[i], dst[j] = dst[j], dst[i]
	})
	return dst[:n]
}
