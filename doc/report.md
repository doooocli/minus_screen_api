# 负一屏 数据分析上报接口文档

- 服务器信息

```json
所有接口请求 body 内容格式   'Content-Type': 'application/x-www-form-urlencoded;charset=utf-8'

线上host：http: //minus-report.adcsnx.com/api/
```

- 错误码

```json
code:
//服务器相关错误集
"UnknownError": 4100,
"RequestFailed": 4101,
//API请求错误集（400x）
"APINotFound":        4001,
"ParamError": 4002,
"NotLogin": 4003,
"UserTypeError": 4004,
"NotHavePermissions": 4005,
"SigTimeExpired":     4006,
"ImageCodeError": 4007,
//服务器相关错误集（500x）
"ServerInternalError": 5000,
"ServerNotAvailable": 5001,
"ServerBusyness": 5002,
"RecordNotFound": 10081,
"UserNotExists": 10082,
"DeviceIdNotFound": 10083,

msg: "APINotFound": "API方法有误",
"ParamError": "参数有误",
"NotLogin": "用户未登录",
"UserTypeError": "用户类型有误",
"NotHavePermissions": "无此权限",
"SigTimeExpired": "签名过期",
"CheckSigFailed": "签名验证有误",
"TokenError": "token有误",
"ImageCodeError": "验证码有误",
"ServerInternalError": "服务器内部错误",
"ServerNotAvailable": "服务不可用",
"ServerBusyness": "服务器繁忙,请稍后重试",
"RecordNotFound": "记录不存在",
"UserNotExists": "用户已存在",
"DeviceIdNotFound": "缺失设备ID",

```

1.上报接口

#### 1.1 数据上报

- POST {host}/Statistics

##### 1.1.2 请求参数

###### 参数

| 名称               | 位置   | 类型     | 必选 | 说明                                                                                                               |
|------------------|------|--------|----|------------------------------------------------------------------------------------------------------------------|
| device_id        | body | string | 是  | 设备唯一标识  md5(GoogleAdId+uuid)                                                                                     |
| event            | body | string | 是  | 事件类型                                                                                                             |
| module_id        | body | int    | 否  | (event=ModuleReport时必带) 模块ID                                                                                     |
| app_id           | body | string | 否  | (event=ModuleReport时必带) 应用ID，即点击哪个应用、小程序的id                                                                      |
| click_num        | body | int    | 否  | (event=ModuleReport时必带) 点击次数（客户端上报模块点击数）                                                                         |
| req_num          | body | int    | 否  | (event=ModuleReport时必带) 请求（刷新，换一换）次数（客户端上报内容接口请求次数                                                               |
| time_list        | body | string | 否  | (event=UserReport时必带)<br/>json 示例([{"start":1750752309,"end":1750752450},{"start":1750752568,"end":1750752980}]) |
| uuid             | body | string | 否  | (event=DeviceReport时必带) uuid                                                                                     |
| google_adid      | body | string | 否  | (event=DeviceReport时必带) GoogleAdId                                                                               |
| ch               | body | string | 否  | (event=DeviceReport时带上) 渠道                                                                                       |
| zch              | body | string | 否  | (event=DeviceReport时带上) 子渠道                                                                                      |
| package_name     | body | string | 否  | (event=DeviceReport/AppBehaviorReport时带上) 包名                                                                     |
| app_version_name | body | string | 否  | (event=DeviceReport时带上) app版本号                                                                                   |
| app_version_code | body | string | 否  | (event=DeviceReport时带上) app版本code                                                                                |
| dev_brand        | body | string | 否  | (event=DeviceReport时带上) 设备品牌                                                                                     |
| dev_model        | body | string | 否  | (event=DeviceReport时带上) 设备型号                                                                                     |
| sys_version      | body | string | 否  | (event=DeviceReport时带上) 系统版本，例如：EMUI，HarmonyOS，MIUI                                                              |
| base_sys_version | body | string | 否  | (event=DeviceReport时带上) 基础系统版本，例如：android10                                                                      |
| dev_screen_size  | body | string | 否  | (event=DeviceReport时带上) 屏幕尺寸                                                                                     |
| user_region      | body | string | 否  | (event=DeviceReport时带上) 用户国家地区json，例如：{"country":"中国","province":"广东省","city":"深圳市","area":"宝安区"}                |
| eid              | body | string | 否  | (event=PerformanceReport时带上) 报错信息的唯一标识                                                                           |
| data_time        | body | int    | 否  | (event=PerformanceReport时必带) 报错时间                                                                                |
| err_type         | body | string | 否  | (event=PerformanceReport时必带) 错误类型                                                                                |
| err_info         | body | string | 否  | (event=PerformanceReport时必带) 错误信息                                                                                |
| behavior         | body | int    | 否  | (event=AppBehaviorReport时必带) 行为类型：1-安装 ， 0-卸载                                                                    |

| event 事件可选值       | 说明            |
|-------------------|---------------|
| ModuleReport      | 模块与内容交互统计     |
| UserReport        | 用户行为统计        |
| DeviceReport      | 机型与设备分布统计     |
| PerformanceReport | 系统性能 & 稳定性统计  |
| AppBehaviorReport | 应用或小程序的安装卸载统计 |
| H5ModuleReport    | H5模块行为统计      |

###### 各事件类型所需参数

- ModuleReport事件参数（模块与内容交互统计）

| 名称        | 位置   | 类型     | 必选  | 说明                          |
|-----------|------|--------|-----|-----------------------------|
| module_id | body | int    | 是   | 模块ID                        |
| app_id    | body | string | 是   | 应用ID，点击哪个应用、小程序的id          |
| click_num | body | int    | 否   | 点击次数（客户端上报模块点击数）            |
| req_num   | body | int    | 否   | 请求（刷新，换一换）次数（客户端上报内容接口请求次数） |

- UserReport事件参数（用户行为统计）

| 名称        | 位置   | 类型     | 必选 | 说明                                                                                     |
|-----------|------|--------|----|----------------------------------------------------------------------------------------|
| time_list | body | string | 是  | json 示例([{"start":1750752309,"end":1750752450},{"start":1750752568,"end":1750752980}]) |

- DeviceReport事件参数 （机型与设备分布统计，负一屏首次打开上报，只需上报一次即可）


| 名称                  | 位置   | 类型     | 必选 | 说明                                                                      |
|---------------------|------|--------|----|-------------------------------------------------------------------------|
| uuid                | body | string | 是  | uuid                                                                    |
| google_adid         | body | string | 是  | GoogleAdId                                                              |
| oaid                | body | string | 否  | oaid                                                                    |
| imei                | body | string | 否  | imei                                                                    |
| imsi                | body | string | 否  | imsi                                                                    |
| ch                  | body | string | 否  | 渠道                                                                      |
| zch                 | body | string | 否  | 子渠道                                                                     |
| package_name        | body | string | 否  | 包名                                                                      |
| app_version_name    | body | string | 否  | app版本号                                                                  |
| app_version_code    | body | string | 否  | app版本code                                                               |
| dev_brand           | body | string | 否  | 设备品牌                                                                    |
| dev_model           | body | string | 否  | 设备型号                                                                    |
| sys_version         | body | string | 否  | 设备系统版本，例如：EMUI，HarmonyOS，MIUI                                           |
| sys_language        | body | string | 否  | 设备系统语言                                                                  |
| android_sys_version | body | string | 否  | 设备android系统版本，例如：android10                                              |
| sdk_version         | body | string | 否  | SDK版本                                                                   |
| dev_screen_size     | body | string | 否  | 屏幕尺寸                                                                    |
| network_type        | body | string | 否  | 用户网络类型                                                                  |
| country_code        | body | string | 否  | 国家地区代码，例如：CN                                                            |
| user_region         | body | string | 否  | 用户地区json，例如：{"country":"中国","province":"广东省","city":"深圳市","area":"宝安区"} |
| dev_cpu             | body | string | 否  | 设备CPU信息                                                                 |
| dev_mem             | body | string | 否  | 设备内存信息                                                                  |
| patch_code          | body | string | 否  | 补丁code                                                                  |


- PerformanceReport事件参数（系统性能 & 稳定性统计）

| 名称         | 位置   | 类型     | 必选 | 说明    |
|------------|------|--------|----|-------|
| err_time   | body | int    | 是  | 报错时间  |
| err_class  | body | string | 是  | 报错类名  |
| err_method | body | string | 是  | 报错方法名 |
| err_line   | body | int    | 是  | 报错行   |
| err_type   | body | string | 是  | 错误类型  |
| err_info   | body | string | 是  | 错误信息  |

- AppBehaviorReport事件参数（应用或小程序的安装卸载统计）

| 名称           | 位置   | 类型     | 必选 | 说明               |
|--------------|------|--------|----|------------------|
| package_name | body | string | 是  | 包名               |
| app_type     | body | string | 是  | 应用类型：0-原生  1-小程序 |
| behavior     | body | int    | 是  | 行为类型：1-安装 ， 0-卸载 |

- H5ModuleReport事件参数（H5模块行为统计）

| 名称        | 位置   | 类型  | 必选 | 说明          |
|-----------|------|-----|----|-------------|
| module_id | body | int | 是  | 模块id        |
| duration  | body | int | 是  | 模块使用时长，单位：秒 |

##### 1.1.3 请求示例

| 参数名       | 参数值                              |
|-----------|----------------------------------|
| device_id | 6984f3270fb1ab4d0cd06e02507178a3 |
| event     | ModuleReport                     |
| module_id | 2                                |
| click_num | 1                                |

##### 2.2.2 返回示例

```json
{
  "Code": 0,
  "Data": "ok"
}
```
