package cache

import (
	"errors"
	"go.manyji.com/lib/formatStruct"
	"go.manyji.com/lib/json"
	"go.manyji.com/lib/mysql"
	"minus_screen_api/internal/db"
	"minus_screen_api/internal/model"
	libcom "minus_screen_api/internal/server/com"
	"minus_screen_api/pkg/errorMsg"
)

var (
	GameHotListCacheDataPrefix        = "gameHotListCacheData"
	ApplicationHotListCacheDataPrefix = "applicationHotListCacheData"
)

// 获取app缓存数据
func SetAppsCache(app *model.AppInfo) error {
	res, err := json.Marshal(app)
	if err != nil {
		return err
	}
	return db.SysRedis().String(app.AppId).Set(res).Error()
}

func GetAppInfoCache(appId string) (*model.AppInfo, error) {
	retData := &model.AppInfo{AppId: ""}
	result, err := db.SysRedis().String(appId).Get().String()
	if err != nil {
		return retData, err
	}

	if result == "" {
		return retData, errors.New(errorMsg.RecordNotFound)
	}
	err = json.Unmarshal([]byte(result), retData)
	if err != nil {
		return retData, err
	}
	return retData, err
}

func SetAppCache(appKey string, app *model.AppInfo) error {
	data, _ := libcom.JsonEncode(app)
	return db.SysRedis().String(appKey).Set(data).Error()
}

// 保存热门应用信息
func SaveAppInfo(apps ...*model.AppInfo) error {
	appDB := db.DB()
	if err := appDB.Transaction(func(tx *mysql.Tx) error {
		for _, v := range apps {
			parseData := formatStruct.ParseStructFields(v, "id")
			sql, values := parseData.FormatAddSqlNoArgs("apps_info")
			_, err := appDB.Exec(sql, values...)
			if err != nil {
				return err
			}
		}
		return nil
	}); err != nil {
		return err
	}
	return nil
}
