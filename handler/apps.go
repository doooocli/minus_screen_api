package handler

import (
	"bytes"
	"context"
	"database/sql"
	"errors"
	"fmt"
	"github.com/PuerkitoBio/goquery"
	"github.com/chromedp/chromedp"
	"go.manyji.com/lib/formatStruct"
	"go.manyji.com/lib/log"
	"minus_screen_api/cache"
	"minus_screen_api/internal/common"
	"minus_screen_api/internal/db"
	"minus_screen_api/internal/model"
	"minus_screen_api/internal/server"
	"minus_screen_api/pkg/errorMsg"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"time"
)

type AppMkHandler struct {
}

func scrollToBottom(repeat int, delay time.Duration) chromedp.Tasks {
	var tasks chromedp.Tasks
	for i := 0; i < repeat; i++ {
		tasks = append(tasks,
			chromedp.Evaluate(`window.scrollTo(0, document.body.scrollHeight)`, nil),
			chromedp.Sleep(delay),
		)
	}
	return tasks
}

func isHTTPURL(s string) bool {
	u, err := url.Parse(s)
	if err != nil {
		return false
	}
	return u.Scheme == "http" || u.Scheme == "https"
}

func (h *AppMkHandler) GetHotAppList(ctx *server.Context) (interface{}, error) {
	var topType int64
	var limit int
	var err error
	var res []interface{}
	var filedKeys []string
	var filedValue []interface{}
	req := []common.CheckArgMap{
		{Key: "module", Msg: "缺少模块ID"},
	}
	err = common.CheckArgRequired(ctx.Args, req...)
	if err != nil {
		return nil, err
	}
	//默认获取应用分类
	//mjName, _ := getMJName("1")
	filedKeys = append(filedKeys, "deleted", "hot_push", "module_id")
	filedValue = append(filedValue, 0, 1, ctx.Args.Get("module"))

	urlFileds := []string{"topType"}
	tableFileds := []string{"top_type"}

	for index, filed := range urlFileds {
		value := ctx.Args.Get(filed)
		if value != "" && value != "-1" {
			filedKeys = append(filedKeys, tableFileds[index])
			filedValue = append(filedValue, value)
		}
	}
	// 拼接 where
	var buffer bytes.Buffer
	if len(filedKeys) > 0 {
		for index, filed := range filedKeys {
			if index == 0 {
				buffer.WriteString(" Where ")
			} else {
				buffer.WriteString(" And ")
			}
			buffer.WriteString(filed)
			buffer.WriteString(" = ?")
			//if filed == "app_category" {
			//	buffer.WriteString("app_category LIKE ?")
			//	v := fmt.Sprintf("%%%s%%", filedValue[index])
			//	filedValue[index] = v
			//} else {
			//	buffer.WriteString(filed)
			//	buffer.WriteString(" = ?")
			//}
		}
	}
	//if t := ctx.Args.Get("topType"); t == "" {
	//	topType = 0
	//} else {
	//	topType, err = strconv.ParseInt(t, 10, 64)
	//	if err != nil {
	//		return err.Error(), nil
	//	}
	//}
	where := buffer.String()
	if n := ctx.Args.Get("num"); n == "" {
		limit = 4
	} else {
		limit, err = strconv.Atoi(n)
		if err != nil {
			return err.Error(), nil
		}
	}

	var querySQL = fmt.Sprintf("SELECT " + formatStruct.ParseStructFields(&model.HotAppInfoData{}, "id").ColsToString() +
		" from apps_info" + where + " ORDER BY weight DESC LIMIT ?;")
	//var querySQL = fmt.Sprintf("SELECT " + formatStruct.ParseStructFields(&model.HotAppInfoData{}, "id").ColsToString() +
	//	" FROM apps_info a WHERE app_category LIKE ? and deleted=0 ORDER BY weight DESC LIMIT ?;")

	rows, err := db.DB().Query(querySQL, append(filedValue, limit)...)
	if err != nil {
		log.Err(fmt.Sprintf("%v %v %v %+v", querySQL, ctx.Args.Get("_ip"), topType, err))
		return nil, err
	}
	defer rows.Close()
	var rank int64
	for rows.Next() {
		rank++
		info := &model.HotAppInfoData{}
		if err = rows.Scan(formatStruct.ParseStructFields(info, "id").GetPtrs()...); err != nil {
			log.Err(err)
			return nil, err
		}
		if info.Icon != "" && !isHTTPURL(info.Icon) {
			var buffer bytes.Buffer
			buffer.WriteString(CDNURL)
			buffer.WriteString(info.Icon)
			info.Icon = buffer.String()
		}

		info.Rank = rank
		//if info.AppSource == 1 {
		//	info.Icon = CDNURL + info.Icon
		//}
		res = append(res, info)
	}
	return res, nil
}

func (h *AppMkHandler) GetAppInfo(ctx *server.Context) (*model.AppInfo, error) {
	appId := ctx.Http.Request.Form.Get("appId")
	if appId == "" {
		return nil, errors.New(errorMsg.ParamError)
	}
	// 查询缓存
	appInfo, err := cache.GetAppInfoCache(appId)
	if err != nil {
		if err.Error() != "redigo: nil returned" {
			log.Err(err)
		} else {
			//查询数据库
			var (
				querySQL = fmt.Sprintf("SELECT " + formatStruct.ParseStructFields(&model.AppInfo{}, "id").ColsToString() +
					" from apps_info a " + "where a.app_id = ?")
			)
			row := db.DB().QueryRow(querySQL, appId)
			if err = row.Scan(formatStruct.ParseStructFields(appInfo, "id").GetPtrs()...); err != nil {
				log.Err(fmt.Sprintf("%v %+v", querySQL, err))
				if err == sql.ErrNoRows {
					return nil, errors.New("未录入此应用，请联系管理员录入该应用")
				}
				return nil, errors.New("未知报错")
			}
			// 缓存没有记录，从google应用市场获取
			// 配置无头浏览器选项
			opts := append(chromedp.DefaultExecAllocatorOptions[:],
				chromedp.Flag("headless", true),    // 无头模式
				chromedp.Flag("disable-gpu", true), // 禁用 GPU（Linux 必须）
				chromedp.Flag("no-sandbox", true),  // 禁用沙盒（容器环境需要）
				chromedp.Flag("user-agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 Chrome/120 Safari/537.36"),
				chromedp.Flag("remote-debugging-port", "9222"),
				chromedp.Flag("proxy-server", "http://192.168.1.228:7890"),
			)

			// 创建浏览器实例
			allocCtx, cancel := chromedp.NewExecAllocator(context.Background(), opts...)
			defer cancel()

			cdpCtx, cancel := chromedp.NewContext(allocCtx, chromedp.WithLogf(func(s string, a ...any) {
				log.Debug(s)
			}))
			//cdpCtx, cancel := chromedp.NewContext(allocCtx)
			defer cancel()

			// 设置超时
			cdpCtx, cancel = context.WithTimeout(cdpCtx, 30*time.Second)
			defer cancel()

			// 访问页面并获取标题
			var aboutHtml, detailHtml string
			err = chromedp.Run(cdpCtx,
				chromedp.Navigate("https://play.google.com/store/apps/details?id="+appId+"&hl=en&gl=US"),
				//chromedp.Sleep(1*time.Second),
				chromedp.WaitVisible(`//div[@class="VMq4uf"]//h2[contains(text(),'About this app')]/../../../..`, chromedp.BySearch),
				chromedp.OuterHTML(`//div[@class="VMq4uf"]//h2[contains(text(),'About this app')]/../../../..`, &aboutHtml, chromedp.BySearch),
				chromedp.WaitVisible(`//div[@class="VMq4uf"]//h2[contains(text(),'app')]/../..//button`, chromedp.BySearch),
				chromedp.Click(`//div[@class="VMq4uf"]//h2[contains(text(),'app')]/../..//button`, chromedp.BySearch),
				chromedp.WaitVisible(`//div[@class="VfPpkd-wzTsW"]`, chromedp.BySearch),
				chromedp.OuterHTML(`//div[@class="VfPpkd-wzTsW"]`, &detailHtml, chromedp.BySearch), // 获取页面 HTML 源代码
			)
			if err != nil {
				log.Err(err)
			}
			//fmt.Println(aboutHtml)
			//fmt.Println(detailHtml)
			totalDoc, err := goquery.NewDocumentFromReader(strings.NewReader(aboutHtml))
			if err != nil {
				log.Err(err)
			}
			//修改分类
			appInfo.AppCategory = appInfo.AppCategory + "," + totalDoc.Find(".VfPpkd-dgl2Hf-ppHlrf-sM5MNb").Eq(1).Text()
			//fmt.Println(detailHtml)
			detailDoc, err := goquery.NewDocumentFromReader(strings.NewReader(detailHtml))
			if err != nil {
				log.Err(err)
			}
			appInfo.AppDetail, _ = detailDoc.Find(".fysCi").Children().Html()

			detailDoc.Find(".sMUprd").Each(func(i int, s *goquery.Selection) {
				switch s.Children().Eq(0).Text() {
				case "Version":
					appInfo.Version = s.Children().Eq(1).Text()
				case "Updated on":
					timeStr := s.Children().Eq(1).Text()
					var tint int64
					if t, err := time.Parse("Jan 2, 2006", timeStr); err != nil {
						log.Err(err)
					} else {
						tint = t.Unix()
					}
					appInfo.UpdateTime = tint
				case "Requires Android":
					appInfo.SysVerRequire = s.Children().Eq(1).Text()
				case "Downloads":
					b := strings.ReplaceAll(regexp.MustCompile(`[\d,]+`).FindString(s.Children().Eq(1).Text()), ",", "")
					var downloads int64
					if b != "" {
						downloads, _ = strconv.ParseInt(b, 10, 64)
					}
					appInfo.Downloads = downloads
				case "Content rating":
					appInfo.AgeRequire = strings.ReplaceAll(s.Children().Eq(1).Text(), "Learn more", "")
				case "Released on":
					timeStr := s.Children().Eq(1).Text()
					var tint int64
					if t, err := time.Parse("Jan 2, 2006", timeStr); err != nil {
						log.Err(err)
					} else {
						tint = t.Unix()
					}
					appInfo.AppPublishTime = tint
				case "Offered by":
					appInfo.Provider = s.Children().Eq(1).Text()
				}
			})
			defer func(info *model.AppInfo) {
				if err = cache.SetAppsCache(info); err != nil {
					log.Err(err)
				}
			}(appInfo)

		}
	}
	return appInfo, nil
}

func (h *AppMkHandler) GetAppHtml(ctx *server.Context) (interface{}, error) {
	resp := "ok"
	categoryId := ctx.Http.Request.Form.Get("category")
	indexUrl := "https://play.google.com/store/apps?device=phone&hl=en&gl=US"
	//sectionName := "Top charts"
	//category := "application"
	//cartClass := ".Si6A0c.itIJzb"
	//scoreClass := ".ubGTjb"
	//appNameClass := ".ubGTjb"
	if categoryId == "2" {
		indexUrl = "https://play.google.com/store/games?device=phone&hl=en&gl=US"
		//category = "games"
		//cartClass = "Si6A0c itIJzb"
		//scoreClass = ".sT93pb.CKzsaf"
	} else if categoryId == "3" {
		indexUrl = "https://play.google.com/store/apps/category/FAMILY?hl=en&gl=US"
		//category = "family"
		//sectionName = "Apps for kids"
		//scoreClass = ".LrNMN"
	}
	// 配置无头浏览器选项
	opts := append(chromedp.DefaultExecAllocatorOptions[:],
		chromedp.Flag("headless", true),    // 无头模式
		chromedp.Flag("disable-gpu", true), // 禁用 GPU（Linux 必须）
		chromedp.Flag("no-sandbox", true),  // 禁用沙盒（容器环境需要）
		chromedp.Flag("user-agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 Chrome/120 Safari/537.36"),
		chromedp.Flag("remote-debugging-port", "9222"),
		chromedp.Flag("proxy-server", "http://192.168.1.228:7890"),
	)

	// 创建浏览器实例
	allocCtx, cancel := chromedp.NewExecAllocator(context.Background(), opts...)
	defer cancel()

	cdpCtx, cancel := chromedp.NewContext(allocCtx, chromedp.WithLogf(func(s string, a ...any) {
		log.Debug("debug: %v", s)
	}))
	//cdpCtx, cancel := chromedp.NewContext(allocCtx)
	defer cancel()

	// 设置超时
	cdpCtx, cancel = context.WithTimeout(cdpCtx, 30*time.Second)
	defer cancel()

	// 访问页面并获取标题
	var tot_free_html, top_grossing_html, top_paid_html string
	err := chromedp.Run(cdpCtx,
		chromedp.Navigate(indexUrl),
		chromedp.Sleep(2*time.Second), // 等待初始加载
		// 执行滚动，模拟“无限下滑”
		scrollToBottom(5, 2*time.Second),
		//免费榜
		chromedp.WaitVisible(`//section/header[@class='oVnAB']//span[contains(text(),'Top')]`, chromedp.BySearch),
		chromedp.OuterHTML(`//section/header[@class='oVnAB']//span[contains(text(),'Top')]/../../..`, &tot_free_html, chromedp.BySearch),
		//畅销榜
		chromedp.WaitVisible(`//section//span[contains(text(),'Top grossing')]`, chromedp.BySearch),
		chromedp.Click(`//section//span[contains(text(),'Top grossing')]/../..`, chromedp.BySearch),
		chromedp.Sleep(2*time.Second),
		chromedp.WaitVisible(`//section/header[@class='oVnAB']//span[contains(text(),'Top')]`, chromedp.BySearch),
		chromedp.OuterHTML(`//section/header[@class='oVnAB']//span[contains(text(),'Top')]/../../..`, &top_grossing_html, chromedp.BySearch),
		//营收榜
		chromedp.WaitVisible(`//section//span[contains(text(),'Top paid')]`, chromedp.BySearch),
		chromedp.Click(`//section//span[contains(text(),'Top paid')]/../..`, chromedp.BySearch),
		chromedp.Sleep(2*time.Second),
		chromedp.WaitVisible(`//section/header[@class='oVnAB']//span[contains(text(),'Top')]`, chromedp.BySearch),
		chromedp.OuterHTML(`//section/header[@class='oVnAB']//span[contains(text(),'Top')]/../../..`, &top_paid_html, chromedp.BySearch),
	)

	if err != nil {
		log.Err(err)
	}
	freeDoc, err := goquery.NewDocumentFromReader(strings.NewReader(tot_free_html))
	if err != nil {
		log.Err(err)
		resp = "未找到排行榜数据"
	} else {
		fmt.Println(tot_free_html)
		topDoc2Data(categoryId, freeDoc, 0)
	}
	grossingDoc, err := goquery.NewDocumentFromReader(strings.NewReader(top_grossing_html))
	if err != nil {
		log.Err(err)
		resp = "未找到排行榜数据"
	} else {
		fmt.Println(top_grossing_html)
		topDoc2Data(categoryId, grossingDoc, 1)
	}
	paidDoc, err := goquery.NewDocumentFromReader(strings.NewReader(top_paid_html))
	if err != nil {
		log.Err(err)
		resp = "未找到排行榜数据"
	} else {
		fmt.Println(top_paid_html)
		topDoc2Data(categoryId, paidDoc, 2)
	}

	return resp, nil
}

func topDoc2Data(categoryId string, doc *goquery.Document, topId int64) {
	doc.Find(".Si6A0c.itIJzb").Each(func(i int, topItem *goquery.Selection) {
		app := new(model.AppInfo)
		//app.Rank = topItem.Find(".vlGucd").Eq(0).Text()
		//app.Rank, _ = strconv.ParseInt(topItem.Find(".vlGucd").Text(), 10, 64)
		app.Name = topItem.Find(".ubGTjb").Eq(0).Text()
		app.TopType = topId

		//app.SmallCategory = topItem.Find(".ubGTjb").Eq(1).Text()
		app.Score, _ = strconv.ParseFloat(strings.TrimSuffix(topItem.Find(".ubGTjb").Eq(2).Text(), "star"), 64)
		src, exists := topItem.Find("img").Attr("src")
		if exists {
			app.Icon = src
		}
		rank, _ := strconv.ParseInt(topItem.Find(".fy9T3c").Eq(0).Text(), 10, 64)
		//设置权重
		app.Weight = 999 - rank
		href, exists := topItem.Attr("href")
		if exists {
			app.Link = "https://play.google.com" + href
		}
		parsedURL, err := url.Parse(href)
		if err != nil {
			log.Err(err)
		}
		app.AppId = parsedURL.Query().Get("id")
		app.CreateTime = time.Now().Unix()
		mjName, _ := getMJName(categoryId)
		app.AppCategory = mjName
		err = cache.SetAppInfoCache(app)
		if err != nil {
			if strings.Contains(err.Error(), "Duplicate entry") {
				log.Info("已存在appID：", app.AppId)
			} else {
				log.Err(err)
			}
		}
		//fmt.Println("排名：", rank)
		//fmt.Println("名称：", app.Name)
		//fmt.Println("评分：", app.Score)
		//fmt.Println("图标缩列图:", src)
		//fmt.Println("链接:", href)
		//fmt.Println("-----------------------------------")
	})
}

func getMJName(id any) (string, error) {
	queryMCSQL := fmt.Sprintf("SELECT " + formatStruct.ParseStructFields(&model.MajorCate{}).ColsToString() +
		" FROM apps_category WHERE id=?")
	mjObject := &model.MajorCate{}
	err := db.DB().QueryRow(queryMCSQL, id).Scan(formatStruct.ParseStructFields(mjObject).GetPtrs()...)
	if err != nil {
		log.Err(fmt.Sprintf("%v %+v", queryMCSQL, err))
		return "", err
	}
	return mjObject.Name, nil
}

type AppsHandler struct {
}

func (h *AppsHandler) GetHotAppList(ctx *server.Context) (interface{}, error) {
	var (
		limit           int
		querySQL        string
		queryfiledValue []interface{}
	)

	req := []common.CheckArgMap{
		{Key: "channel", Msg: "缺少渠道参数"},
		{Key: "region", Msg: "缺少国家地区参数"},
		{Key: "lang", Msg: "缺少语言参数"},
		{Key: "module", Msg: "缺少模块ID"},
	}
	err := common.CheckArgRequired(ctx.Args, req...)
	if err != nil {
		return nil, err
	}
	// 传入参数
	filedKeys, filedValue := parseUrlData([]string{"module", "channel", "region", "lang"},
		[]string{"mtd.module_id", "cl.channel_id", "cla.country_code", "cla.lang_code"}, ctx.Args)

	// 查看缓存
	key := fmt.Sprintf("%v-%v-%v-%v", filedValue[0], filedValue[1], filedValue[2], filedValue[3])
	list := cache.GetHotAppsListCache(key)

	// 默认参数
	filedKeys = append(filedKeys, "mt.status", "mt.deleted", "cl.status", "cla.deleted")
	filedValue = append(filedValue, 1, 0, 1, 0)

	// 处理num
	if n := ctx.Args.Get("num"); n == "" {
		limit = 4
	} else {
		limit, err = strconv.Atoi(n)
		if err != nil {
			return nil, err
		}
	}

	// 缓存没有记录
	if len(list) == 0 {
		// 拼接 where
		where := common.GetWhereStr(filedKeys)

		count := 0
		var queryCountSQL = "SELECT count(*) AS count FROM module_template_detail mtd JOIN module_template mt ON mtd.template_id=mt.id " +
			"AND mtd.record_id<>-1 JOIN channel_list cl ON mt.channel_id=cl.id JOIN country_language cla ON mt.country_lang_id=cla.id " + where
		db.DB().QueryRow(queryCountSQL, filedValue...).Scan(&count)

		if count == 0 {
			//判断是否存在通用语言模板
			var langCode = filedValue[3]
			var commonCount = 0
			var queryCommonCountSQL = "SELECT count(*) AS count FROM module_template mt JOIN country_language cla ON mt.country_lang_id=cla.id " +
				"WHERE mt.is_default=1 AND cla.lang_code=?"
			_ = db.DB().QueryRow(queryCommonCountSQL, filedValue[3]).Scan(&commonCount)
			// 不存在使用默认英文
			if commonCount == 0 {
				langCode = "en"
			}
			// 通用模板
			queryfiledValue = append(queryfiledValue, filedValue[0], langCode)
			querySQL = "SELECT " + formatStruct.ParseStructFields(&model.HotAppInfoTData{}).ColsToString() +
				" FROM module_template_detail mtd JOIN module_template mt ON mtd.template_id=mt.id AND mtd.record_id<>-1 " +
				"JOIN apps_info ai ON mtd.record_id=ai.id AND ai.deleted=0 JOIN country_language cla ON mt.country_lang_id=cla.id " +
				"WHERE mt.status=1 AND mt.deleted=0 AND mtd.module_id=? AND cla.lang_code=? AND mt.is_default=1 ORDER BY mtd.weight DESC LIMIT ?;"
		} else {
			queryfiledValue = append(queryfiledValue, filedValue...)
			querySQL = "SELECT " + formatStruct.ParseStructFields(&model.HotAppInfoTData{}).ColsToString() +
				" FROM module_template_detail mtd JOIN module_template mt ON mtd.template_id=mt.id AND mtd.record_id<>-1 " +
				"JOIN channel_list cl ON mt.channel_id=cl.id JOIN country_language cla ON mt.country_lang_id=cla.id " +
				"JOIN apps_info ai ON mtd.record_id=ai.id AND ai.deleted=0 " + where + " ORDER BY mtd.weight DESC LIMIT ?;"
		}

		rows, err := db.DB().Query(querySQL, append(queryfiledValue, limit)...)
		if err != nil {
			log.Err(fmt.Sprintf("%v %+v", ctx.Args.Get("_ip"), err))
			return nil, err
		}
		defer rows.Close()
		var rank int64
		for rows.Next() {
			rank++
			info := &model.HotAppInfoTData{}
			if err = rows.Scan(formatStruct.ParseStructFields(info).GetPtrs()...); err != nil {
				log.Err(err)
				return nil, err
			}
			if info.Icon != "" && !isHTTPURL(info.Icon) {
				info.Icon = CDNURL + info.Icon
			}
			info.Rank = rank
			list = append(list, info)
		}
		// 写入缓存
		cache.SetHotAppsListCache(key, list)
	} else {
		if len(list) > limit {
			return list[0:limit], nil
		}
	}
	return list, nil
}
