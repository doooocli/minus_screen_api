# 读取配置
## 说明

> [GoDoc文档](http://192.168.1.89:3002/pkg/lib/config)

config包在读取配置的时候会按照以下顺序加载配置，后读取的值会以前面的值为默认值并覆盖前面的值
1. DB (mysql,redis,etcd...)
2. ../conf/app.ini
3. ../conf/[app_name].ini
4. app_name conf_path
5. command args

以args中第一个不以-起始的参数作为conf_path。conf_path以/或.起始的直接作为路径使用，否则默认在../conf目录中

## 使用

```
import "lib/config"

var cfgEtcdNamespace = config.String("etcd.namespace", "fhzb", "etcd key start with")
var cfgEtcdAddrs = config.Strings("etcd.addrs", nil, "etcd addrs")
```

配置文件
```
#这是注释。注释必须独占一行，不支持行内注释

#在文件开头或在[]命名空间内的完整key名即本身，如下面的：max.clients，ip
max.clients = 200

#命名空间，其下所有的key的完整key名以etcd.开头
[etcd]

#etcd.namespace
namespace = fhzb

#两个相同的key被认为是一个数组：cfgEtcdAddrs == ["192.168.1.89:123","192.168.1.89:456","192.168.1.89:789"]
addrs     = 192.168.1.89:123
addrs     = 192.168.1.89:456
          = 192.168.1.89:789
#key为空的时候默认等于前一个key

#命名空间以.起始表示继续上级命名空间

#etcd.client
[.client]

#etcd.client.port
port = 1234

#etcd.client.net
[..net]

#etcd.client.net.host
host = 127.0.0.1

#etcd.server
[.server]

[]
ip = 127.0.0.1

#如果字符串值中含有需要转义的字符，需将字符串放在双引号内。命令行参数转义与文件不同，具体自行搜索
text = "what a good\nshit"

#以@开头的值会被当作文件名，文件内容不做转义的成为实际的值。文件读取失败相当于值为空字符串。
#文件根目录为config.Dir()
text.from.file = @path/filename.txt

#以$结尾的命名空间$会依次被替换为0,1,2...，$只能在命名空间末尾使用

#aa.0.bb
[aa.$]
bb = 111
#aa.1.bb
[aa.$]
bb = 222

#aa.2
[aa.$]
#aa.2.0.cc
[.$]
cc = 333
#aa.2.1.cc
[.$]
cc = 444

#并且原以$结尾的命名空间会自动生成值为替换次数的key
# aa.$ = 2
# var cnt = config.Int("aa.$", 0, "[aa.$]数量")
# var cnt = config.Int("aa.2.$", 0, "[aa.2.$]数量")


```

命令行参数
```
app_name -ip=127.0.0.1 --max-client=200 --etcd-namespace=fhzb --etcd-addrs=192.168.1.89:123 --etcd-addrs=192.168.1.89:456 --text-from-file=@pathfilename.txt
```