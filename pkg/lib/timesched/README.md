# 读取配置
## 说明

> [GoDoc文档](http://192.168.1.89:3002/pkg/lib/timesched)

## 使用

```
package main

import (
	"fmt"
	"lib/app"
	"lib/timesched"
	"time"
)

func main() {
	app.Start()

	//每天
	//02:00:00
	//04:00:00
	//05:00:00
	//06:00:00
	//03:30:00
	sch, err := timesched.Parse("h2,4-6m0s0 | h3 m30 s0")
	if err != nil {
		fmt.Println(err)
		return
	}

	fmt.Println(sch.Check(time.Date(2020, time.Month(3), 3, 2, 0, 0, 0, time.Local))) //true
	fmt.Println(sch.Check(time.Date(2020, time.Month(3), 3, 2, 0, 1, 0, time.Local))) //false

	go func() {
		time.Sleep(time.Second * 10)
		sch.Stop()
	}()

	sch.Start(func(t time.Time) {
		fmt.Println(t)
	})
}

```

格式
```
#2020-03-02 09:42:13
timesched.Parse("Y2020M3D2h9m42s13")

#每秒
timesched.Parse("")

#每分钟30秒
timesched.Parse("s30")

#每周一12点30分
timesched.Parse("W1h12m30s0")

#周一到周五18点
timesched.Parse("W1-5h18m0s0")

#周一到周五18点每10分钟
timesched.Parse("W1-5h18m0,10,20,30,40,50s0")

#2月5月6月7月周一到周五18点每10分钟
timesched.Parse("M2,5-7W1-5h18m0,10,20,30,40,50s0")

```
