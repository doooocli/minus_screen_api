# 负一屏 App 接口文档

- 服务器信息

```json
api链接：http: //127.0.0.1:10806/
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

- POST {host}/GetRecommendTickers

##### 2.1.1 请求参数

- 无

##### 2.1.2 返回示例

```json
{
  "Code": 0,
  "Data": {
    "list": [
      {
        //公司名称
        "company_name": "APPLE",
        //股票代码
        "ticker": "AAPL"
      },
      {
        "company_name": "GOOGLE",
        "ticker": "GOOG"
      },
      {
        "company_name": "MICROSOFT",
        "ticker": "MSFT"
      },
      {
        "company_name": "AMAZON",
        "ticker": "AMZN"
      }
    ]
  }
}
```

#### 2.2 获取某股票当天实时数据

- POST {host}/GetFinanceLiveInfo

##### 2.2.1 请求参数

| 名称     | 位置   | 类型     | 必选  | 说明               |
|--------|------|--------|-----|------------------|
| ticker | body | string | 是   | 股票代码             |

##### 2.2.2 返回示例

```json
{
  "Code": 0,
  "Data": {
    "Meta": {
      "Currency": "CNY",
      "Symbol": "002594.SZ",
      "ExchangeName": "SHZ",
      "InstrumentType": "EQUITY",
      "FirstTradeDate": 1309397400,
      "gmtoffset": 28800,
      "Timezone": "CST",
      "ExchangeTimezoneName": "Asia/Shanghai",
      "CurrentTradingPeriod": {
        "Pre": {
          "Timezone": "CST",
          "End": 1747186200,
          "Start": 1747186200,
          "gmtoffset": 28800
        },
        "Regular": {
          "Timezone": "CST",
          "End": 1747206000,
          "Start": 1747186200,
          "gmtoffset": 28800
        },
        "Post": {
          "Timezone": "CST",
          "End": 1747206000,
          "Start": 1747206000,
          "gmtoffset": 28800
        }
      },
      "DataGranularity": "1m",
      "ValidRanges": [
        "1d",
        "5d",
        "1mo",
        "3mo",
        "6mo",
        "1y",
        "2y",
        "5y",
        "10y",
        "ytd",
        "max"
      ]
    },
    "Timestamp": [
      1747191240,
      1747191300,
      1747191360,
      1747191420,
      1747191480,
      1747191540,
      1747191570
    ],
    "Indicators": {
      "Quote": [
        {
          "Low": [
            364.54998779296875,
            365.2699890136719,
            365.29998779296875,
            365.5400085449219,
            364.7300109863281,
            364.7300109863281,
            365.80999755859375
          ],
          "Volume": [
            0,
            108200,
            105900,
            76100,
            152800,
            119550,
            0
          ],
          "High": [
            367.6000061035156,
            367.79998779296875,
            367.79998779296875,
            367.989990234375,
            368,
            0,
            367.8500061035156
          ],
          "Open": [
            367.6000061035156,
            367.6000061035156,
            367.7900085449219,
            367.7900085449219,
            367.989990234375,
            0,
            367.8500061035156
          ],
          "Close": [
            367.4800109863281,
            367.70001220703125,
            367.7900085449219,
            367.989990234375,
            367.9800109863281,
            0,
            367.8500061035156
          ]
        }
      ],
      "Unadjclose": null,
      "Adjclose": null
    }
  }
}
```

#### 2.3 某股票某段时间的数据

- POST {host}/GetFinanceList

##### 2.3.1 请求参数

| 名称     | 位置   | 类型     | 必选  | 说明                            |
|--------|------|--------|-----|-------------------------------|
| start  | body | string | 是   | 开始日期  yyyy-mm-dd 例如2025-05-14 |
| end    | body | string | 是   | 结束日期  yyyy-mm-dd 例如2025-05-14 |
| ticker | body | string | 是   | 股票代码                          |

##### 2.3.2 返回示例

```json
{
  "Code": 0,
  "Data": {
    "Meta": {
      "Currency": "CNY",
      "Symbol": "002594.SZ",
      "ExchangeName": "SHZ",
      "InstrumentType": "EQUITY",
      "FirstTradeDate": 1309397400,
      "gmtoffset": 28800,
      "Timezone": "CST",
      "ExchangeTimezoneName": "Asia/Shanghai",
      "CurrentTradingPeriod": {
        "Pre": {
          "Timezone": "CST",
          "End": 1747186200,
          "Start": 1747186200,
          "gmtoffset": 28800
        },
        "Regular": {
          "Timezone": "CST",
          "End": 1747206000,
          "Start": 1747186200,
          "gmtoffset": 28800
        },
        "Post": {
          "Timezone": "CST",
          "End": 1747206000,
          "Start": 1747206000,
          "gmtoffset": 28800
        }
      },
      "DataGranularity": "1d",
      "ValidRanges": [
        "1d",
        "5d",
        "1mo",
        "3mo",
        "6mo",
        "1y",
        "2y",
        "5y",
        "10y",
        "ytd",
        "max"
      ]
    },
    "Timestamp": [
      1747191891
    ],
    "Indicators": {
      "Quote": [
        {
          "Low": [
            363.3599853515625
          ],
          "Volume": [
            5311390
          ],
          "High": [
            370
          ],
          "Open": [
            360.75
          ],
          "Close": [
            367.20001220703125
          ]
        }
      ],
      "Unadjclose": null,
      "Adjclose": [
        {
          "Adjclose": [
            367.20001220703125
          ]
        }
      ]
    }
  }
}
```