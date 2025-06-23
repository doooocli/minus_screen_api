# 负一屏 数据分析上报接口文档

- 服务器信息

```json
所有接口请求 body 内容格式   'Content-Type': 'application/x-www-form-urlencoded;charset=utf-8'
线上host：https: //www.adcsnx.com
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

###### 公共参数

| 名称 | 位置 | 类型 | 必选 | 说明     |
|-----------|------|--------|-----|--------|
| device_id | body | string | 是 | 设备唯一标识 |
| event | body | string | 是 | 事件类型   |

| event 事件可选值| 说明| 
|---|---|
| ModuleReport | 模块与内容交互统计|
| UserReport | 用户行为统计|
| DeviceReport | 机型与设备分布统计|
| PerformanceReport | 系统性能 & 稳定性统计|

###### 各事件参数

- ModuleReport事件参数

| 名称     | 位置   | 类型  | 必选  | 说明     |
|--------|------|-----|-----|--------|
| open_num | body | int | 是   | 打开次数   |
| duration | body | int | 是   | 时长，单位秒 |

##### 2.2.2 返回示例

- 前端注意判空，当天9:30前或者周末节假日没有数据返回

```json
{
  "Code": 0,
  "Data": {
    //股票指标数据
    "indicators": [
      {
        //时间戳（秒） 2025-05-15 09:30:00
        "timestamp": 1747272600,
        //最低价
        "low": 370.5,
        //成交量
        "volume": 0,
        //最高价
        "high": 372.8800048828125,
        //开盘价
        "open": 372.79998779296875,
        //收盘价
        "close": 370.5,
        "adjclose": 0
      },
      {
        //2025-05-15 09:31:00
        "timestamp": 1747272660,
        "low": 370.20001220703125,
        "volume": 146550,
        "high": 371.0799865722656,
        "open": 370.8900146484375,
        "close": 370.760009765625,
        "adjclose": 0
      },
      {
        //2025-05-15 09:32:00
        "timestamp": 1747272720,
        "low": 370.6000061035156,
        "volume": 159900,
        "high": 371.07000732421875,
        "open": 370.760009765625,
        "close": 370.739990234375,
        "adjclose": 0
      }
    ],
    //股票元信息
    "meta": {
      "currency": "HKD",
      "symbol": "0700.HK",
      "exchange_name": "HKG",
      "full_exchange_name": "HKSE",
      "instrument_type": "EQUITY",
      "first_trade_date": 1087349400,
      "gmt_offset": 28800,
      "timezone": "HKT",
      "exchange_timezone_name": "Asia/Hong_Kong",
      "fifty_two_week_high": 547,
      "fifty_two_week_low": 349,
      "regular_market_time": 1748592501,
      "regular_market_price": 498.2,
      "regular_market_day_high": 506.5,
      "regular_market_day_low": 496.6,
      "regular_market_day_open": 506,
      "regular_market_volume": 28284104,
      "long_name": "TENCENT",
      "short_name": "TENCENT",
      "chart_previous_close": 510.5,
      "previous_close": 510.5,
      "scale": 3,
      "price_hint": 3
    },
    //昨天收盘价
    "yesterday_close": 373.1000061035156
  }
}
```