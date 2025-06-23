# 读取配置
## 说明

> [GoDoc文档](http://192.168.1.89:3002/pkg/lib/adminToken)

## 使用

```
package main

import (
	"fmt"
	"lib/app"
	"lib/adminToken"
	"time"
	"lib/log"
	"net"
	"net/http"
)
func main() {
	app.Start()

	.....
	//验证登录初始化cookie
	_, err = AdminToken.CreateToken(uid,  w, r)
	if err != nil {
		//第二个参数支持任意，容易传递其他东西
	}

	//核对cookie 并且返回uid
	uid := AdminToken.GetLoginUid(r)
}

// AdminToken.DistoryToken(w,r) //退出登录，清除cookie记录
```



```
