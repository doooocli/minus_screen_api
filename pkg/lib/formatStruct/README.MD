# 读取配置
## 说明

> [GoDoc文档](http://192.168.1.89:3002/pkg/lib/formatStruct)

## 使用

```
package main

import (
	"fmt"
	"lib/formatStruct"
	"time"
)

func test(){
    parseData := formatStruct.ParseStructFields(&CnHighPlugInfo{}, "Id", "Filter", "CreateId", "CreateTime")
	ctx.Args.Set("ModId", convert.ToString(ctx.Uid))
	ctx.Args.Set("ModTime", convert.ToString(time.Now().Unix()))
	sql, values := parseData.FormatUpdateSql("cnHighPlugInfo", ctx.Args, "Id")
	_, err := db.Exec(sql, values...)
}

```
