package cache

import (
	"fmt"
	"go.manyji.com/lib/formatStruct"
	"go.manyji.com/lib/log"
	"go.manyji.com/lib/redis"
	"minus_screen_api/internal/db"
	"minus_screen_api/internal/model"
	libcom "minus_screen_api/internal/server/com"
	"strconv"
	"strings"
)

var (
	NewsViewCacheDataPrefix       = "newsViewCacheData"
	NewsChoiceDataCacheDataPrefix = "newsChoiceDataCacheData"
	LangCacheDataPrefix           = "langCacheData"
	// newsDomain                    = *config.String("news.domain", "http://192.168.1.30:10920", "新闻详情页")
	defaultLang              = 3
	defaultLangName          = "en"
	NewsChoiceTemplatePrefix = "newsChoiceTemplateCacheData" // 精选资讯模板缓存
	NewsCateTemplatePrefix   = "newsCateTemplateCacheData"   // 资讯分类模板缓存
	NewsMTListPrefix         = "newsMTListCacheData"         // 资讯归属模板列表缓存
)

// 获取缓存数据
func GetChoiceNewsCacheOld(module int, lang int) ([]*model.NewsData, error) {
	var (
		cacheNum = 50
		conds    = []string{
			"n.status = 2",
			"n.deleted = 0",
			"n.module = " + strconv.Itoa(module),
			"s.lang = " + strconv.Itoa(lang),
		}
	)
	list := []*model.NewsData{}
	newsDomain := getNewsDomain()
	k := NewsChoiceDataCacheDataPrefix
	key := fmt.Sprintf("%d-%d", module, lang)
	isset, _ := db.SysRedis().Hash(k).HExists(key).Bool()
	if isset {
		cacheData, _ := db.SysRedis().Hash(k).HGet(key).String()
		err := libcom.JsonDecode(cacheData, &list)
		if err != nil {
			log.Err(fmt.Sprintf("%v ", err))
		}
		return list, err
	}
	var (
		querySQL = fmt.Sprintf("SELECT "+formatStruct.ParseStructFields(&model.NewsData{}, "n.content").ColsToString()+
			" FROM news  as n INNER JOIN news_source as s ON n.source_id = s.id AND s.status = 1 "+
			"WHERE %v   ORDER BY published DESC LIMIT ? ", strings.Join(conds, " AND "))
	)
	row, err := db.DB().Query(querySQL, cacheNum)
	if err != nil {
		log.Err(fmt.Sprintf("GetChoiceNews %+v %+v", querySQL, err))
		return list, err
	}
	defer row.Close()
	desLen := 300
	for row.Next() {
		info := &model.NewsData{}
		if err := row.Scan(formatStruct.ParseStructFields(info, "n.content").GetPtrs()...); err != nil {
			log.Err(fmt.Sprintf("%+v %+v", querySQL, err))
			continue
		}
		info.Link = fmt.Sprintf("%s%s%d", newsDomain, "/detail?id=", info.Id)
		// 截取简介
		runes := []rune(info.Description)
		info.Description = string(runes)
		if len(runes) > desLen {
			info.Description = string(runes[:desLen])
		}
		list = append(list, info)
	}
	if len(list) == 0 {
		return list, nil
	}
	_Json, err := libcom.JsonEncode(list)
	err = db.SysRedis().Hash(k).HSet(key, _Json).Error()
	db.SysRedis().Key(k).Expire(1800).Error()
	if err != nil {
		log.Err(fmt.Sprintf("GetChoiceNews 缓存数据失败 %v", err))
	}
	return list, nil
}

// 获取查看次数缓存
func GetNewsViewsCache(id int64) (int64, error) {
	return db.SysRedis().Zset(NewsViewCacheDataPrefix).ZScore(id).Int64()
}

// 保存查看次数缓存
func SaveNewsViewCache(id int64) error {
	item := &redis.ZData{
		Score:  1,
		Member: id,
	}
	return db.SysRedis().Zset(NewsViewCacheDataPrefix).ZIncrBy(item).Error()
}

type Lang struct {
	Id    int    `json:"id" field:"id"`
	Short string `json:"short" field:"short"`
}

// 获取语言
func GetLang(lang string) (int, string) {
	lang = strings.ToLower(lang)
	result := GetLangCache()
	if val, ok := result[lang]; ok {
		return val, lang
	}
	return defaultLang, defaultLangName
}

// 获取语言缓存数据
func GetLangCache() map[string]int {
	list, _ := db.SysRedis().String(LangCacheDataPrefix).Get().String()
	result := map[string]int{}
	if list == "" {
		querySQL := "SELECT id,short FROM lang"
		row, err := db.DB().Query(querySQL)
		defer row.Close()
		if err != nil {
			log.Err(fmt.Sprintf("GetLang 获取数据失败 %v", err))
			return result
		}
		for row.Next() {
			info := &Lang{}
			if err := row.Scan(formatStruct.ParseStructFields(info).GetPtrs()...); err != nil {
				log.Err(fmt.Sprintf("%+v %+v", querySQL, err))
				continue
			}
			result[info.Short] = info.Id
		}
		if len(result) == 0 {
			return result
		}
		_Json, err := libcom.JsonEncode(result)
		//保存语言缓存
		db.SysRedis().String(LangCacheDataPrefix).Set(_Json).Error()
		db.SysRedis().Key(LangCacheDataPrefix).Expire(7200).Error()
	} else {
		libcom.JsonDecode(list, &result)
	}
	return result
}

/******* 新接口缓存 *******/
// 获取精选资讯缓存
func GetChoiceNewsCache(key string) []*model.NewsTData {
	list := []*model.NewsTData{}
	k := NewsChoiceTemplatePrefix
	isset, _ := db.SysRedis().Hash(k).HExists(key).Bool()
	if isset {
		cacheData, _ := db.SysRedis().Hash(k).HGet(key).String()
		err := libcom.JsonDecode(cacheData, &list)
		if err != nil {
			log.Err(fmt.Sprintf("%v ", err))
		}

	}
	return list
}

// 写入精选资讯缓存
func SetChoiceNewsCache(key string, list []*model.NewsTData) {
	k := NewsChoiceTemplatePrefix
	_Json, err := libcom.JsonEncode(list)
	err = db.SysRedis().Hash(k).HSet(key, _Json).Error()
	db.SysRedis().Key(k).Expire(1800).Error()
	if err != nil {
		log.Err(fmt.Sprintf("SetChoiceNewsCache 缓存数据失败 %v", err))
	}
}

// 获取资讯分类缓存
func GetNewsCateCache(key string) []*model.NewsSourceTData {
	list := []*model.NewsSourceTData{}
	k := NewsCateTemplatePrefix
	isset, _ := db.SysRedis().Hash(k).HExists(key).Bool()
	if isset {
		cacheData, _ := db.SysRedis().Hash(k).HGet(key).String()
		err := libcom.JsonDecode(cacheData, &list)
		if err != nil {
			log.Err(fmt.Sprintf("%v ", err))
		}

	}
	return list
}

// 写入资讯分类缓存
func SetNewsCateCache(key string, list []*model.NewsSourceTData) {
	k := NewsCateTemplatePrefix
	_Json, err := libcom.JsonEncode(list)
	err = db.SysRedis().Hash(k).HSet(key, _Json).Error()
	db.SysRedis().Key(k).Expire(1800).Error()
	if err != nil {
		log.Err(fmt.Sprintf("SetNewsCateCache 缓存数据失败 %v", err))
	}
}

// 获取资讯模板列表缓存
func GetNewsMTListCache(key string) []string {
	var list []string
	k := NewsMTListPrefix
	isset, _ := db.SysRedis().Hash(k).HExists(key).Bool()
	if isset {
		cacheData, _ := db.SysRedis().Hash(k).HGet(key).String()
		err := libcom.JsonDecode(cacheData, &list)
		if err != nil {
			log.Err(fmt.Sprintf("%v ", err))
		}

	}
	return list
}

// 写入资讯模板列表缓存
func SetNewsMTListCache(key string, list []string) {
	k := NewsMTListPrefix
	_Json, err := libcom.JsonEncode(list)
	err = db.SysRedis().Hash(k).HSet(key, _Json).Error()
	_ = db.SysRedis().Key(k).Expire(1800).Error()
	if err != nil {
		log.Err(fmt.Sprintf("SetNewsMTListCache 缓存数据失败 %v", err))
	}
}

func getNewsDomain() string {
	newsDomain := ""
	querySQL := "SELECT html_url FROM module_config WHERE en_alias='news';"
	db.DB().QueryRow(querySQL).Scan(&newsDomain)
	return newsDomain
}
