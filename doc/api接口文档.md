# 负一屏 App 接口文档

- 服务器信息

```json
api链接：http: //127.0.0.1:10860/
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

### 1.用户相关

- 无

### 2.股票资源相关

#### 2.1 获取推荐股票

- POST {host}/GetRecommendSymbol

##### 2.1.1 请求参数

- 无

##### 2.1.2 返回示例

```json
{
  "Code": 0,
  "Data": {
    "list": [
      {
        //名称
        "company_name": "道琼斯工业平均指数",
        //股票代码
        "symbol": "DJIA"
      },
      {
        "company_name": "标普500指数",
        "symbol": "ES=F"
      },
      {
        "company_name": "纳斯达克综合指数",
        "symbol": "NQ=F"
      },
      {
        "company_name": "英国富时100指数",
        "symbol": "^FTSE"
      },
      {
        "company_name": "德国DAX指数",
        "symbol": "^GDAXI"
      },
      {
        "company_name": "法国CAC40指数",
        "symbol": "^FCHI"
      },
      {
        "company_name": "日经225指数",
        "symbol": "^N225"
      },
      {
        "company_name": "香港恒生指数",
        "symbol": "^HSI"
      },
      {
        "company_name": "沪深300指数",
        "symbol": "000300.SS"
      }
    ]
  }
}
```

#### 2.2 获取某股票当天实时数据

- POST {host}/GetFinanceLive

##### 2.2.1 请求参数

| 名称     | 位置   | 类型     | 必选  | 说明               |
|--------|------|--------|-----|------------------|
| symbol | body | string | 是   | 股票代码             |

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
      "currency": "CNY",
      "symbol": "002594.SZ",
      "exchange_name": "SHZ",
      "instrument_type": "EQUITY",
      "first_trade_date": 1309397400,
      "gmt_offset": 28800,
      "timezone": "CST",
      "exchange_timezone_name": "Asia/Shanghai",
      "fifty_two_week_high": 403.4,
      "fifty_two_week_low": 206.58,
      "regular_market_day_high": 385,
      "regular_market_day_low": 369.28,
      "regular_market_volume": 20880137,
      "long_name": "BYD Company Limited",
      "short_name": "BYD COMPANY LTD"
    },
    //昨天收盘价
    "yesterday_close": 373.1000061035156
  }
}
```

#### 2.3 某股票的不同Period的数据

- POST {host}/GetFinanceInfo

##### 2.3.1 请求参数

| 名称     | 位置   | 类型     | 必选  | 说明                                      |
|--------|------|--------|-----|-----------------------------------------|
| symbol | body | string | 是   | 股票代码                                    |
| period | body | string | 是   | 时段  示例： 1D   1W   1M   3M   6M  YTD  1Y |

- 注意 period = 1D 时是当天间隔1分钟的实时数据

##### 2.3.2 返回示例

- 示例请求参数：symbol=0770.HK  period=1W

```json
{
  "Code": 0,
  "Data": {
    //股票指标数据
    "indicators": [
      {
        //时间戳(秒)  20250509
        "timestamp": 1746754200,
        "low": 492,
        "volume": 13777285,
        "high": 503.5,
        "open": 500,
        "close": 494.6000061035156,
        "adjclose": 0
      },
      {
        //20250512
        "timestamp": 1747013400,
        "low": 499,
        "volume": 35846811,
        "high": 521.5,
        "open": 504,
        "close": 517.5,
        "adjclose": 0
      },
      {
        //20250513
        "timestamp": 1747099800,
        "low": 505.5,
        "volume": 23119901,
        "high": 520,
        "open": 520,
        "close": 506,
        "adjclose": 0
      },
      {
        //20250514
        "timestamp": 1747186200,
        "low": 510.5,
        "volume": 24294663,
        "high": 521,
        "open": 512,
        "close": 521,
        "adjclose": 0
      },
      {
        //20250515
        "timestamp": 1747272600,
        "low": 515,
        "volume": 32799956,
        "high": 532,
        "open": 531.5,
        "close": 520,
        "adjclose": 0
      },
      {
        //20250516
        "timestamp": 1747358961,
        "low": 515,
        "volume": 823933,
        "high": 532,
        "open": 531.5,
        "close": 510.5,
        "adjclose": 0
      }
    ],
    //股票的元信息
    "meta": {
      "currency": "HKD",
      "symbol": "0700.HK",
      "exchange_name": "HKG",
      "instrument_type": "EQUITY",
      "first_trade_date": 1087349400,
      "gmt_offset": 28800,
      "timezone": "HKT",
      "exchange_timezone_name": "Asia/Hong_Kong",
      "fifty_two_week_high": 547,
      "fifty_two_week_low": 349,
      "regular_market_day_high": 532,
      "regular_market_day_low": 515,
      "regular_market_volume": 823933,
      "long_name": "TENCENT",
      "short_name": "TENCENT"
    }
  }
}
```

#### 2.4 搜索股票信息

- POST {host}/SearchFinance

##### 2.4.1 请求参数

| 名称     | 位置   | 类型     | 必选  | 说明                                      |
|--------|------|--------|-----|-----------------------------------------|
| symbol | body | string | 是   | 股票代码                                    |

##### 2.4.2 返回示例

- 前端注意判空

```json
{
  "Code": 0,
  "Data": {
    "indicators": [
      {
        "timestamp": 1747363254,
        "low": 508,
        "volume": 8149403,
        "high": 517,
        "open": 509.5,
        "close": 510,
        "adjclose": 0
      }
    ],
    "meta": {
      "currency": "HKD",
      "symbol": "0700.HK",
      "exchange_name": "HKG",
      "instrument_type": "EQUITY",
      "first_trade_date": 1087349400,
      "gmt_offset": 28800,
      "timezone": "HKT",
      "exchange_timezone_name": "Asia/Hong_Kong",
      "fifty_two_week_high": 547,
      "fifty_two_week_low": 349,
      "regular_market_day_high": 517,
      "regular_market_day_low": 508,
      "regular_market_volume": 8149403,
      "long_name": "TENCENT",
      "short_name": "TENCENT"
    }
  }
}
```