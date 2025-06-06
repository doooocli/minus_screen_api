package handler

import (
	"fmt"
	"go.manyji.com/lib/formatStruct"
	"go.manyji.com/lib/log"
	"minus_screen_api/internal/db"
	"minus_screen_api/internal/model"
	"minus_screen_api/internal/server"
)

type ConfigHandler struct {
}

func (c *ConfigHandler) GetConfigList(ctx *server.Context) (interface{}, error) {

	querySql := "select " + formatStruct.ParseStructFields(&model.ModuleConfig{}).ColsToString() +
		" from `module_config` where status=1" +
		" order by `weight` desc"
	rows, err := db.DB().Query(querySql)
	if err != nil {
		log.Err(fmt.Sprintf("%v %+v", querySql, err))
		return nil, err
	}
	defer rows.Close()

	list := []model.ModuleConfig{}
	for rows.Next() {
		item := model.ModuleConfig{}
		if err = rows.Scan(formatStruct.ParseStructFields(&item).GetPtrs()...); err != nil {
			log.Err(fmt.Sprintf("%v %+v", querySql, err))
			return nil, err
		}
		list = append(list, item)
	}

	return list, nil
}
