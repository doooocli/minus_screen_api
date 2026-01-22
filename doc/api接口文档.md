# 负一屏 App 接口文档

____

>### 修改日志

| 日期         | 功能                              | 接口                               | 模块类型 | 修改类型 | 说明                        |
|------------|---------------------------------|----------------------------------|------|------|---------------------------|
| 2025-09-11 | [模块配置列表V1](#73-获取模块配置)          | /V1/module/ModuleConfigList      | 模块列表 | 新增   | 新增V1获取模块列表                |
| 2025-09-11 | [精选资讯列表V1](#35-获取精选资讯列表)        | /V1/news/GetChoiceNews           | 新闻资讯 | 新增   | 新增V1获取精选资讯列表              |
| 2025-09-11 | [热门应用列表V1](#52-获取热门应用列表)        | /V1/apps/GetHotAppList           | 应用市场 | 新增   | 新增V1获取热门应用列表              |
| 2025-09-11 | [轮播图列表V1](#91-获取轮播图列表)          | /V1/viewpager/GetViewpagerList   | 轮播图  | 新增   | 新增V1获取轮播图列表               |
| 2025-09-11 | [H5游戏列表V1](#62-获取推荐游戏)          | /V1/game/GetRecommendGames       | H5游戏 | 新增   | 新增V1获取H5游戏列表              |
| 2025-09-15 | [发现模块V1列表](#74-获取发现模块列表)        | /V1/discover/DiscoverList        | 发现   | 新增   | 新增V1获取发现模块列表              |
| 2025-09-15 | [资讯分类V1列表](#36-资讯分类)            | /V1/news/GetNewsCate             | 新闻资讯 | 新增   | 新增V1获取资讯分类列表              |
| 2025-09-16 | [推荐股票V1列表](#26-获取推荐股票)          | /V1/stock/GetRecommendSymbol     | 股票   | 新增   | 新增V1获取推荐股票列表              |
| 2025-09-16 | [推荐小程序V1列表](#82-获取小程序列表)        | /V1/mini_program/GetMiniPrograms | 小程序  | 新增   | 新增V1获取推荐小程序列表             |
| 2025-09-26 | [模块详细信息](#72-获取模块信息)            | /ModuleConfigInfo                | -    | 新增   | 新增获取模块信息接口                |
| 2025-09-26 | [发现模块V1列表](#75-获取发现模块列表)        | /V1/discover/DiscoverList        | 发现   | 修改   | V1发现模块列表新增网页链接字段html_url  |
| 2025-10-09 | [版本检查接口](#101-app检查版本更新)        | /V1/app/CheckAppVersion          | -    | 新增   | 客户端APP版本检查更新              |
| 2025-11-11 | [标签内容列表](#76-获取标签内容列表)          | /V1/tag_content/TagContentList   | -    | 新增   | 获取标签内容列表                  |
| 2025-11-13 | [当地国家地区电台列表](#111-获取当地国家地区电台列表) | /V1/stations/GetRegionStations   | -    | 新增   | 获取当地国家地区电台列表              |
| 2025-11-13 | [搜索电台列表](#112-搜索电台列表)           | /V1/stations/SearchStations      | -    | 新增   | 搜索电台列表                    |
| 2025-11-13 | [电台国家地区列表](#113-获取电台国家地区列表)     | /V1/stations/GetCountries        | -    | 新增   | 获取电台国家地区列表                |
| 2025-11-20 | [搜索电台信息](#114-搜索电台信息)           | /V1/stations/GetStation          | -    | 新增   | 通过UUID获取电台数据              |
| 2025-11-20 | [电台模块列表](#115-获取电台模块列表)         | /V1/stations/GetStationList      | 广播电台 | 新增   | 获取电台模块列表                  |
| 2025-11-24 | [模块搜索配置](#77-获取模块搜索配置)          | /V1/module/GetModuleSearch       | -    | 新增   | 获取模块搜索配置                  |
| 2025-12-09 | [资讯详情](#33-资讯详情)                | /GetNewsInfo                     | 新闻资讯 | 修改   | 新增字段mt_list，为前端回显相应模板语言列表 |
| 2025-12-12 | [补丁检查接口](#102-app检查补丁更新)        | /V1/app/CheckAppPatch            | -    | 新增   | 客户端APP补丁检查更新              |
| 2025-12-12 | [表单提交接口](#121-官网表单提交)           | /V1/form/EmailSubmit             | -    | 新增   | 官网表单提交邮件地址                |
| 2025-12-12 | [获所有分类](#131-获所有分类)             | /V1/book/Category                | -    | 新增   | 获取书籍所有分类                  |
| 2025-12-12 | [获取分类下的书籍](#132-获取分类下的书籍)       | /V1/book/CategoryBooks           | -    | 新增   | 获取分类下的书籍                  |
| 2025-12-12 | [获取随机书籍列表](#133-获取随机书籍列表)       | /V1/book/ShuffledList            | -    | 新增   | 获取随机书籍列表                  |
| 2025-12-12 | [获取书籍详情](#134-获取书籍详情)           | /V1/book/BookDetail              | -    | 新增   | 获取书籍详情                    |
| 2025-12-12 | [搜索书籍](#135-搜索书籍)               | /V1/book/SearchBooks             | -    | 新增   | 搜索书籍                      |
| 2025-12-18 | [书籍排行榜](#136-书籍排行榜)             | /V1/book/Rankings                | -    | 新增   | 书籍排行榜                     |
| 2025-12-18 | [热门城市信息](#45-获取热门城市信息)          | /GeHotCityInfo                   | 天气   | 新增   | 获取热门城市信息                  |
| 2025-12-18 | [实时空气质量](#46-获取实时空气质量)          | /GetAirQualityData               | 天气   | 新增   | 获取实时空气质量                  |
| 2025-12-18 | [空气质量小时预报](#47-获取空气质量小时预报)      | /GetAirQualityHourlyData         | 天气   | 新增   | 获取空气质量小时预报                |
| 2025-12-18 | [空气质量每日预报 ](#48-获取空气质量每日预报)     | /GetAirQualityDailyData          | 天气   | 新增   | 获取空气质量每日预报                |
| 2025-12-18 | [天气指数预报](#49-获取天气指数预报)          | /GetWeatherIndexData             | 天气   | 新增   | 获取天气指数预报                  |
| 2025-12-25 | [股票数据状态检测](#25-获取股票数据状态)        | /HasFinanceRecentData            | -    | 新增   | 获取股票数据状态                  |
| 2026-01-22 | [股票搜索V1](#27-股票搜索)              | /V1/stock/SearchFinance          | 股票   | 新增   | 股票搜索列表                    |

- 服务器信息

```json
测试 api链接：http: //127.0.0.1:10860/

线上ip host：http: //35.240.167.184:10860
线上host：https: //www.adcsnx.com/api
```

### 请求 body 内容格式   'Content-Type': 'application/x-www-form-urlencoded;charset=utf-8'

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

### 一、用户相关接口

- 无

### 二、股票资源相关接口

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

#### 2.3 某股票的不同Period的数据

- POST {host}/GetFinanceInfo

##### 2.3.1 请求参数

| 名称     | 位置   | 类型     | 必选  | 说明                                      |
|--------|------|--------|-----|-----------------------------------------|
| symbol | body | string | 是   | 股票代码                                    |
| period | body | string | 是   | 时段  示例： 1D   1W   1M   3M   6M  YTD  1Y |

- 注意 period = 1D 时是当天间隔1分钟的实时数据

##### 2.3.2 返回示例

- 示例请求参数：symbol=0770.HK period=1W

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
    "yesterday_close": 23934.98046875
  }
}
```

#### 2.4 搜索股票信息

- POST {host}/SearchFinance

##### 2.4.1 请求参数

| 名称     | 位置   | 类型     | 必选  | 说明          |
|--------|------|--------|-----|-------------|
| symbol | body | string | 是   | 股票代码，或者公司名称 |

##### 2.4.2 返回示例

- 前端注意判空

```json
{
  "Code": 0,
  "Data": [
    {
      "indicators": [
        //最近交易日
        {
          "timestamp": 1748333282,
          "low": 505.5,
          "volume": 23119901,
          "high": 520,
          "open": 520,
          "close": 506,
          "adjclose": 0
        },
        //上一个交易日
        {
          "timestamp": 1748223000,
          "low": 510.5,
          "volume": 24294663,
          "high": 521,
          "open": 512,
          "close": 521,
          "adjclose": 0
        }
      ],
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
      }
    },
    {
      "indicators": [
        //最近交易日
        {
          "timestamp": 1748007000,
          "low": 65.1500015258789,
          "volume": 2367700,
          "high": 66.11000061035156,
          "open": 65.3499984741211,
          "close": 65.61000061035156,
          "adjclose": 0
        },
        //上一个交易日
        {
          "timestamp": 1747920600,
          "low": 66.6500015258789,
          "volume": 5539100,
          "high": 68.52999877929688,
          "open": 67.44999694824219,
          "close": 67.87999725341797,
          "adjclose": 0
        }
      ],
      "meta": {
        "currency": "USD",
        "symbol": "TCEHY",
        "exchange_name": "PNK",
        "instrument_type": "EQUITY",
        "first_trade_date": 1262701800,
        "gmt_offset": -14400,
        "timezone": "EDT",
        "exchange_timezone_name": "America/New_York",
        "fifty_two_week_high": 71.82,
        "fifty_two_week_low": 44.96,
        "regular_market_day_high": 65.9,
        "regular_market_day_low": 64.63,
        "regular_market_volume": 535358,
        "long_name": "Tencent Holdings Limited",
        "short_name": "Tencent Holding Ltd."
      }
    }
  ]
}
```

#### 2.5 获取股票数据状态

检测股票数据状态

- POST {host}/CheckFinanceData

##### 2.5.1 请求参数

| 名称      | 位置   | 类型     | 必选        | 说明   |
|---------|------|--------|-----------|------|
| symbol  | body | string | 是         | 股票代码 |

##### 2.5.2 响应参数

| 名称        | 说明                                  |
|-----------|-------------------------------------|
| status     | `-1`-该股票无效/退市/不存在 `0`-该股票无近期数据 `1`-股票数据正常 |

##### 2.5.3 返回示例

```json
{
    "Code": 0,
    "Data": {
        "msg": "该股票无近期数据",
        "status": 0
    }
}
```

#### 2.6 获取推荐股票

- POST {host}/V1/stock/GetRecommendSymbol

##### 2.6.1 请求参数

| 名称      | 位置   | 类型     | 必选        | 说明    |
|---------|------|--------|-----------|-------|
| module  | body | int    | 是         | 模块id  |
| channel | body | string | 否         | 渠道号   |
| region  | body | string | 否 （默认 CN） | 国家或地区 |
| lang    | body | string | 否 （默认 zh） | 语言    |
| num     | body | int    | 否 （默认5条）  | 数量    |

##### 2.6.2 返回示例

```json
{
    "Code": 0,
    "Data": [
        {
            "company_name": "沪深300指数",
            "symbol": "000300.SS",
            "weight": 77
        },
        {
            "company_name": "法国CAC40指数",
            "symbol": "^FCHI",
            "weight": 66
        },
        {
            "company_name": "香港恒生指数",
            "symbol": "^HSI",
            "weight": 33
        },
        {
            "company_name": "日经225指数",
            "symbol": "^N225",
            "weight": 11
        }
    ]
}
```

#### 2.7 股票搜索

- POST {host}/V1/stock/SearchFinance

##### 2.7.1 请求参数

| 名称     | 位置   | 类型     | 必选       | 说明          |
|--------|------|--------|----------|-------------|
| symbol | body | string | 是        | 搜索股票代码或股票名称 |
| limit  | body | int    | 否（默认 20） | 分页数据量       |
| offset | body | int    | 否（默认 0）  | 分页起始位置      |

##### 2.7.2 响应参数

| 名称             | 说明                  |
|----------------|---------------------|
| current_offset | 当前位置参数              |
| list           | 搜索的股票列表             |
| symbol         | 股票代码                |
| name           | 股票名称(DB)            |
| stock_info     | 股票信息(Finance API返回) |

##### 2.7.2 返回示例

```json
{
  "Code": 0,
  "Data": {
    "current_offset": 11,
    "list": [
      {
        "symbol": "000006.SZ",
        "name": "Shenzhen Zhenye (Group) Co.,Ltd.",
        "stock_info": {
          "meta": {
            "currency": "CNY",
            "symbol": "000006.SZ",
            "exchange_name": "SHZ",
            "full_exchange_name": "Shenzhen",
            "instrument_type": "EQUITY",
            "first_trade_date": 704338200,
            "gmt_offset": 28800,
            "timezone": "CST",
            "exchange_timezone_name": "Asia/Shanghai",
            "fifty_two_week_high": 15.5,
            "fifty_two_week_low": 5.15,
            "regular_market_time": 1769063910,
            "regular_market_price": 9.52,
            "regular_market_day_high": 9.65,
            "regular_market_day_low": 9.3,
            "regular_market_day_open": 9.1899995803833,
            "regular_market_volume": 39189422,
            "long_name": "SHEN ZHENYE A",
            "short_name": "SHN ZHENYE GROUP",
            "chart_previous_close": 9.92,
            "previous_close": 0,
            "scale": 0,
            "price_hint": 2
          },
          "indicators": [
            {
              "timestamp": 1769063910,
              "low": 9.300000190734863,
              "volume": 39189422,
              "high": 9.649999618530273,
              "open": 9.1899995803833,
              "close": 9.520000457763672,
              "adjclose": 0
            },
            {
              "timestamp": 1768959000,
              "low": 9.149999618530273,
              "volume": 83340316,
              "high": 10.039999961853027,
              "open": 9.25,
              "close": 9.649999618530273,
              "adjclose": 0
            }
          ],
          "yesterday_close": 9.92
        }
      },
      {
        "symbol": "000007.SZ",
        "name": "Shenzhen Quanxinhao Co., Ltd.",
        "stock_info": {
          "meta": {
            "currency": "CNY",
            "symbol": "000007.SZ",
            "exchange_name": "SHZ",
            "full_exchange_name": "Shenzhen",
            "instrument_type": "EQUITY",
            "first_trade_date": 703128600,
            "gmt_offset": 28800,
            "timezone": "CST",
            "exchange_timezone_name": "Asia/Shanghai",
            "fifty_two_week_high": 12.88,
            "fifty_two_week_low": 4.87,
            "regular_market_time": 1769063910,
            "regular_market_price": 11.31,
            "regular_market_day_high": 11.37,
            "regular_market_day_low": 11.11,
            "regular_market_day_open": 11.260000228881836,
            "regular_market_volume": 4495950,
            "long_name": "QUANXINHAO",
            "short_name": "SHENZHEN QUANXINHA",
            "chart_previous_close": 12.16,
            "previous_close": 0,
            "scale": 0,
            "price_hint": 2
          },
          "indicators": [
            {
              "timestamp": 1769063910,
              "low": 11.109999656677246,
              "volume": 4495950,
              "high": 11.369999885559082,
              "open": 11.260000228881836,
              "close": 11.3100004196167,
              "adjclose": 0
            },
            {
              "timestamp": 1768959000,
              "low": 10.899999618530273,
              "volume": 7146100,
              "high": 11.300000190734863,
              "open": 10.899999618530273,
              "close": 11.279999732971191,
              "adjclose": 0
            }
          ],
          "yesterday_close": 12.16
        }
      },
      {
        "symbol": "000010.SZ",
        "name": "Shenzhen Ecobeauty Co., Ltd.",
        "stock_info": {
          "meta": {
            "currency": "CNY",
            "symbol": "000010.SZ",
            "exchange_name": "SHZ",
            "full_exchange_name": "Shenzhen",
            "instrument_type": "EQUITY",
            "first_trade_date": 814757400,
            "gmt_offset": 28800,
            "timezone": "CST",
            "exchange_timezone_name": "Asia/Shanghai",
            "fifty_two_week_high": 5.25,
            "fifty_two_week_low": 2.16,
            "regular_market_time": 1769063913,
            "regular_market_price": 3.67,
            "regular_market_day_high": 3.76,
            "regular_market_day_low": 3.63,
            "regular_market_day_open": 3.549999952316284,
            "regular_market_volume": 14022400,
            "long_name": "ECOBEAUTY",
            "short_name": "SHENZHEN ECOBEAUTY",
            "chart_previous_close": 3.57,
            "previous_close": 0,
            "scale": 0,
            "price_hint": 4
          },
          "indicators": [
            {
              "timestamp": 1769063913,
              "low": 3.630000114440918,
              "volume": 14022400,
              "high": 3.759999990463257,
              "open": 3.549999952316284,
              "close": 3.6700000762939453,
              "adjclose": 0
            },
            {
              "timestamp": 1768959000,
              "low": 3.549999952316284,
              "volume": 20121601,
              "high": 3.7200000286102295,
              "open": 3.569999933242798,
              "close": 3.680000066757202,
              "adjclose": 0
            }
          ],
          "yesterday_close": 3.57
        }
      }
    ]
  }
}
```

### 三、新闻资讯接口

#### 3.1 精选资讯

- POST {host}/GetChoiceNews

##### 3.1.1 请求参数

| 名称   | 位置 | 类型   | 必选           | 说明   |
| ------ | ---- | ------ | -------------- | ------ |
| num    | body | int    | 否 （默认5条） | 数量   |
| module | body | int    | 否             | 模块id |
| lang   | body | string | 否 （默认 en） | 语言   |

##### 3.1.2 返回示例

- 描述内容过长时,注意隐藏

```json
{
  "Code": 0,
  "Data": {
    "list": [
      {
        "id": 77,
        "cover": "https://nettools1.oxyry.com/image?url=https%3A%2F%2Fimage.gcores.com%2Fb82554303d5d61284ce4863c3005cd00-1270-498.jpg",
        "title": "《木偶往事》将于6月25日登陆 Nintendo Switch",
        "description": "由 Flatter Than Earth 打造、Daedalic Entertainment 发行的手绘解谜冒险游戏《木偶往事》将于 6 月 25 日正式登陆 Nintendo Switch 平台。即日起至 6 月 24 日期间，玩家可通过 Nintendo eShop 预购本作并享受 8 折优惠！\n&lt;内嵌内容，请前往机核查看&gt;这款画风精致的 2.5D 解谜平台游戏是对“讲故事”这项艺术的致敬。游戏将经典的平台跳跃玩法与剧院灵感交织的奇幻世界相结合，为玩家带来别具一格的舞台冒险。《木偶往事》Switch 版也将加入此前已在 PC、PlayStation 5、Xbox Series X|S 和 Steam Deck 上推出的版本阵容。\n在这场穿梭木偶王国的旅途中，玩家将扮演舞台工人 Nieve 与与她命运相连的木偶 Drev，共同探索一个充满危机与奇遇的魔幻剧场世界。游戏结合了创新的“线索”机制、双主角解谜设计以及精心绘制的手工舞台，讲述了一段温暖而诡异的童话旅程。游戏特色包括：\n双主角操作：同时操控 Drev 与 Nieve，发挥他们各自的独特能力，解决充满变化的谜题。\n线索机制：利用神奇的“线”操控机关、互动道具、解锁隐藏区域。\n手绘剧院舞台：沉浸在灵感源自古典舞台剧的精美布景与可收集服饰中。\n剧情驱动冒险：重建被遗忘的剧场布景，揭开幽暗“后台世界”背后的秘密。\n\n《木偶往事》以其独特的艺术风格和情感叙事，为玩家呈现一个充满失落故事、变换舞台与戏剧谜题的世界。踏上归途，在一幕幕被遗忘的布景之间，与命运之线紧密相连的伙伴一同揭开谜团，重返地上的华丽舞台！",
        "content": "",
        "link": "https://www.gcores.com/articles/199614",
        "views": 0,
        "published": 1748503929
      },
      {
        "id": 67,
        "cover": "",
        "title": "US trade court blocks Trump's sweeping tariffs",
        "description": "Watch: Trump slams \"Taco\" acronym given to tariff flip-flopsA US federal court has ruled that President Donald Trump overstepped his authority by imposing global tariffs, in a major blow to a key part of his economic policies.The Court of International Trade ruled that an emergency law invoked by the White House does not provide unilateral authority to impose tariffs on nearly every country.The Manhattan-based court said the US Constitution gives Congress exclusive powers to regulate commerce with other nations and this is not superseded by the president's remit to safeguard the economy.The Trump administration can appeal against the ruling in federal court.The lawsuit, filed by the nonpartisan Liberty Justice Center on behalf of five small businesses that import goods from countries targeted by the duties, was the first major legal challenge to Trump's so-called \"Liberation Day\" tariffs.The case is one of seven legal challenges to the administration's trade policies, along with challenges from 13 US states and other groups of small businesses.Global financial markets have been on a rollercoaster ride since Trump announced the sweeping tariffs on 2 April as some measures were reversed or reduced as the White House negotiated with foreign governments.",
        "content": "",
        "link": "https://www.bbc.com/news/articles/c8xgdj9kyero",
        "views": 0,
        "published": 1748484354
      }
    ]
  }
}
```

#### 3.2 资讯列表

- POST {host}/GetNews

##### 3.2.1 请求参数

| 名称       | 位置 | 类型 | 必选          | 说明     |
| ---------- | ---- | ---- | ------------- | -------- |
| page_index | body | int  | 否 （默认1）  | 分页页码 |
| page_size  | body | int  | 否 （默认30） | 分页条数 |
| source_id  | body | int  | 否            | 分类id   |

##### 3.2.2 返回示例

- 描述内容过长时,注意隐藏

```json
{
  "Code": 0,
  "Data": {
    "list": [
      {
        "id": 81,
        "cover": "https://nettools1.oxyry.com/image?url=https%3A%2F%2Fimage.gcores.com%2Fbbd5acc7e2978ef417c80b1589b66933-1267-713.jpg",
        "title": "精确平台跳跃游戏《求死之路 HardAF》将于6月5日发售",
        "description": "精确平台跳跃游戏《求死之路 HardAF》将于6月5日晚20时发售。《求死之路》（HardAF）是一款在黑暗中精准高速运动的高难度2D平台跳跃游戏。游戏共有60个充满刺激的挑战关（共6个大关，每个大关10小关），6个BOSS，并包含本地多人模式，支持2-4人同屏竞技。此外，游戏还提供关卡编辑器，你可以创作自己的地图并让全球玩家进行挑战。你的通关成绩还将以排行榜的方式展现在游戏中！\n&lt;内嵌内容，请前往机核查看&gt;\n游戏售价为24元，首发折扣8折，折后仅19.8元！用血迹照亮地图，通关解锁新章节和面具，在永不停歇的跑、跳、冲刺中直到通关！游戏特色\nl 血浆四溅，经典的横版平台跳跃手感，但又独具特色。\nl 基于精准高速运动设计的2D平台跳跃游戏玩法。跑、跳、冲刺，一遍遍尝试去挑战我们精心制作的关卡。\nl 庞大的故事剧情，一个包含6个章节，一共60多个高难度关卡。\nl 解锁各类面具来装饰你的角色。\nl 使用内置的关卡编辑器制作并分享自己的关卡，你还能下载、游玩、评价别人的自制关卡，一起破解难关！\nl 冲上排行榜，打败朋友的记录！\n\n&lt;内嵌内容，请前往机核查看&gt;",
        "content": "",
        "link": "https://www.gcores.com/articles/199624",
        "views": 0,
        "published": 1748512743
      },
      {
        "id": 80,
        "cover": "https://nettools1.oxyry.com/image?url=https%3A%2F%2Fimage.gcores.com%2F6d5170b4c45ce6195db76997cc316f78-1600-900.jpg",
        "title": "XGPU多贵都得续，游戏very easy也很有趣，录音笔 VOL.461",
        "description": "【录音笔】是GPASS推出的一档全新会员专享节目，内容来自机核办公室日程生活和工作中的一些短小记录，每期时长十几分钟左右（大概吧）。内容也许是一些不成体统的碎碎念，也许是一些突然发疯的暴言，还有可能是哪个缺德的把办公室里真实的日常对话（dui ma）偷偷录了下来，总之就连我们自己现在也不知道每期会有哪些人参与，会录些什么。",
        "content": "",
        "link": "https://www.gcores.com/radios/199615",
        "views": 0,
        "published": 1748509200
      }
    ],
    "total": 78
  }
}
```

#### 3.3 资讯详情

- POST {host}/GetNewsInfo

##### 3.3.1 请求参数

| 名称 | 位置 | 类型 | 必选 | 说明   |
| ---- | ---- | ---- | ---- | ------ |
| id   | body | int  | 是   | 资讯id |

##### 3.3.2 返回示例

```json
{
  "Code": 0,
  "Data": {
    "info": {
      "id": 80,
      "cover": "https://nettools1.oxyry.com/image?url=https%3A%2F%2Fimage.gcores.com%2F6d5170b4c45ce6195db76997cc316f78-1600-900.jpg",
      "title": "XGPU多贵都得续，游戏very easy也很有趣，录音笔 VOL.461",
      "description": "【录音笔】是GPASS推出的一档全新会员专享节目，内容来自机核办公室日程生活和工作中的一些短小记录，每期时长十几分钟左右（大概吧）。内容也许是一些不成体统的碎碎念，也许是一些突然发疯的暴言，还有可能是哪个缺德的把办公室里真实的日常对话（dui ma）偷偷录了下来，总之就连我们自己现在也不知道每期会有哪些人参与，会录些什么。",
      "content": "<img src=\"https://nettools1.oxyry.com/image?url=https%3A%2F%2Fimage.gcores.com%2F6d5170b4c45ce6195db76997cc316f78-1600-900.jpg%3Fx-oss-process%3Dimage%2Fresize%2Climit_1%2Cm_fill%2Cw_626%2Ch_292%2Fquality%2Cq_90\" /><p>【录音笔】是GPASS推出的一档全新会员专享节目，内容来自机核办公室日程生活和工作中的一些短小记录，每期时长十几分钟左右（大概吧）。内容也许是一些不成体统的碎碎念，也许是一些突然发疯的暴言，还有可能是哪个缺德的把办公室里真实的日常对话（dui ma）偷偷录了下来，总之就连我们自己现在也不知道每期会有哪些人参与，会录些什么。    </p>",
      "link": "https://www.gcores.com/radios/199615",
      "views": 0,
      "published": 1748509200
    },
    "mt_list": [
      "1_0BHLRNZ0_CN_zh-hant",
      "1_0BHLRNZ0_SG_zh-hant"
    ]
  }
}
```
注意：
缓存不存在，mt_list可能为null

#### 3.4 资讯分类

- POST {host}/GetNewsCate

##### 3.4.1 请求参数

| 名称   | 位置   | 类型     | 必选        | 说明 |
|------|------|--------|-----------|----|
| lang | body | string | 否 （默认 en） | 语言 |

##### 3.4.2 返回示例

```json
{
  "Code": 0,
  "Data": {
    "list": [
      {
        "source_id": 1,
        "name": "社会"
      },
      {
        "source_id": 3,
        "name": "游戏"
      },
      {
        "source_id": 6,
        "name": "科技"
      }
    ]
  }
}
```

#### 3.5 获取精选资讯列表

- POST {host}/V1/news/GetChoiceNews

##### 3.5.1 请求参数

| 名称      | 位置   | 类型     | 必选        | 说明    |
|---------|------|--------|-----------|-------|
| module  | body | int    | 是         | 模块id  |
| channel | body | string | 否         | 渠道号   |
| region  | body | string | 否 （默认 CN） | 国家或地区 |
| lang    | body | string | 否 （默认 zh） | 语言    |
| num     | body | int    | 否 （默认5条）  | 数量    |

##### 3.5.2 返回示例

- 描述内容过长时,注意隐藏

```json
{
  "Code": 0,
  "Data": {
    "list": [
      {
        "id": 77,
        "cover": "https://nettools1.oxyry.com/image?url=https%3A%2F%2Fimage.gcores.com%2Fb82554303d5d61284ce4863c3005cd00-1270-498.jpg",
        "title": "《木偶往事》将于6月25日登陆 Nintendo Switch",
        "description": "由 Flatter Than Earth 打造、Daedalic Entertainment 发行的手绘解谜冒险游戏《木偶往事》将于 6 月 25 日正式登陆 Nintendo Switch 平台。即日起至 6 月 24 日期间，玩家可通过 Nintendo eShop 预购本作并享受 8 折优惠！\n&lt;内嵌内容，请前往机核查看&gt;这款画风精致的 2.5D 解谜平台游戏是对“讲故事”这项艺术的致敬。游戏将经典的平台跳跃玩法与剧院灵感交织的奇幻世界相结合，为玩家带来别具一格的舞台冒险。《木偶往事》Switch 版也将加入此前已在 PC、PlayStation 5、Xbox Series X|S 和 Steam Deck 上推出的版本阵容。\n在这场穿梭木偶王国的旅途中，玩家将扮演舞台工人 Nieve 与与她命运相连的木偶 Drev，共同探索一个充满危机与奇遇的魔幻剧场世界。游戏结合了创新的“线索”机制、双主角解谜设计以及精心绘制的手工舞台，讲述了一段温暖而诡异的童话旅程。游戏特色包括：\n双主角操作：同时操控 Drev 与 Nieve，发挥他们各自的独特能力，解决充满变化的谜题。\n线索机制：利用神奇的“线”操控机关、互动道具、解锁隐藏区域。\n手绘剧院舞台：沉浸在灵感源自古典舞台剧的精美布景与可收集服饰中。\n剧情驱动冒险：重建被遗忘的剧场布景，揭开幽暗“后台世界”背后的秘密。\n\n《木偶往事》以其独特的艺术风格和情感叙事，为玩家呈现一个充满失落故事、变换舞台与戏剧谜题的世界。踏上归途，在一幕幕被遗忘的布景之间，与命运之线紧密相连的伙伴一同揭开谜团，重返地上的华丽舞台！",
        "content": "",
        "link": "https://www.gcores.com/articles/199614",
        "views": 0,
        "published": 1748503929
      },
      {
        "id": 67,
        "cover": "",
        "title": "US trade court blocks Trump's sweeping tariffs",
        "description": "Watch: Trump slams \"Taco\" acronym given to tariff flip-flopsA US federal court has ruled that President Donald Trump overstepped his authority by imposing global tariffs, in a major blow to a key part of his economic policies.The Court of International Trade ruled that an emergency law invoked by the White House does not provide unilateral authority to impose tariffs on nearly every country.The Manhattan-based court said the US Constitution gives Congress exclusive powers to regulate commerce with other nations and this is not superseded by the president's remit to safeguard the economy.The Trump administration can appeal against the ruling in federal court.The lawsuit, filed by the nonpartisan Liberty Justice Center on behalf of five small businesses that import goods from countries targeted by the duties, was the first major legal challenge to Trump's so-called \"Liberation Day\" tariffs.The case is one of seven legal challenges to the administration's trade policies, along with challenges from 13 US states and other groups of small businesses.Global financial markets have been on a rollercoaster ride since Trump announced the sweeping tariffs on 2 April as some measures were reversed or reduced as the White House negotiated with foreign governments.",
        "content": "",
        "link": "https://www.bbc.com/news/articles/c8xgdj9kyero",
        "views": 0,
        "published": 1748484354
      }
    ]
  }
}
```

#### 3.6 资讯分类

- POST {host}/V1/news/GetNewsCate

##### 3.6.1 请求参数

| 名称      | 位置   | 类型     | 必选        | 说明    |
|---------|------|--------|-----------|-------|
| module  | body | int    | 是         | 模块id  |
| channel | body | string | 否         | 渠道号   |
| region  | body | string | 否 （默认 CN） | 国家或地区 |
| lang    | body | string | 否 （默认 zh） | 语言    |

##### 3.6.2 返回示例

```json
{
    "Code": 0,
    "Data": {
        "list": [
            {
                "source_id": 12,
                "name": "汽车",
                "weight": 21
            },
            {
                "source_id": 10,
                "name": "科技",
                "weight": 20
            }
        ]
    }
}
```

### 四、天气接口

#### 4.1 城市位置信息

- POST {host}/GetCityInfo

##### 4.1.1 请求参数

| 名称     | 位置 | 类型   | 必选           | 说明                                                         |
| -------- | ---- | ------ | -------------- | ------------------------------------------------------------ |
| location | body | string | 是             | 需要查询地区的名称，支持文字、以英文逗号分隔的[经度,纬度坐标](https://dev.qweather.com/docs/resource/glossary/#coordinate)（十进制，最多支持小数点后两位）、[LocationID](https://dev.qweather.com/docs/resource/glossary/#locationid)或[Adcode](https://dev.qweather.com/docs/resource/glossary/#adcode)（仅限中国城市）。例如 `location=北京` 或 `location=116.41,39.92` |
| adm      | body | string | 否             | 当location传递的为文字时，可能会出现重名的城市，例如陕西省西安市、吉林省辽源市下辖的西安区和黑龙江省牡丹江市下辖的西安区，此时会根据[Rank值](https://dev.qweather.com/docs/resource/glossary/#rank)排序返回所有结果。在这种情况下，可以通过`adm`参数的方式进一步确定需要查询的城市或地区，例如`location=西安&adm=黑龙江` |
| range    | body | string | 否             | 搜索范围，可设定只在某个国家或地区范围内进行搜索，国家和地区名称需使用[ISO 3166 所定义的国家代码](https://dev.qweather.com/docs/resource/glossary/#iso-3166)。如果不设置此参数，搜索范围将在所有城市。例如 `range=cn` |
| number   | body | int    | 否（默认 1）   | 返回结果的数量，取值范围1-20，默认返回1个结果                |
| lang     | body | string | 否 （默认 zh） | 多语言设置，请阅读[多语言](https://dev.qweather.com/docs/resource/language/)文档，了解我们的多语言是如何工作、如何设置以及数据是否支持多语言 |

##### 4.1.2 返回示例

* 接口返回的城市信息 可以缓存在本地，location.id可以用作后续接口参数

```json
{
  "Code": 0,
  "Data": {
    "location": {
      "name": "崇阳",
      "id": "101200704",
      "lat": "29.54101",
      "lon": "114.04996",
      "adm2": "咸宁",
      "adm1": "湖北省",
      "country": "中国",
      "tz": "Asia/Shanghai",
      "utcOffset": "+08:00",
      "isDst": "0",
      "type": "city",
      "rank": "35",
      "fxLink": "https://www.qweather.com/weather/chongyang-101200704.html"
    }
  }
}
```

#### 4.2 获取实时天气

- POST {host}/GetNowWeather

##### 4.2.1 请求参数

| 名称     | 位置 | 类型   | 必选           | 说明                                                         |
| -------- | ---- | ------ | -------------- | ------------------------------------------------------------ |
| location | body | string | 是             | `location`**(必选)**需要查询地区的[LocationID](https://dev.qweather.com/docs/resource/glossary/#locationid)例如 `location=101010100` |
| lang     | body | string | 否 （默认 zh） | 多语言设置，请阅读[多语言](https://dev.qweather.com/docs/resource/language/)文档，了解我们的多语言是如何工作、如何设置以及数据是否支持多语言 |
| unit     | body | string | 否（默认 m）   | 数据单位设置，可选值包括`unit=m`（公制单位，默认）和`unit=i`（英制单位）。更多选项和说明参考[度量衡单位](https://dev.qweather.com/docs/resource/unit)。 |

##### 4.2.2 返回示例

```json
{
  "Code": 0,
  "Data": {
    "now": {
      "obsTime": "2025-05-30T11:08+08:00",
      "temp": "27",
      "feelsLike": "26",
      "icon": "101",
      "text": "多云",
      "wind360": "180",
      "windDir": "南风",
      "windScale": "3",
      "windSpeed": "13",
      "humidity": "39",
      "precip": "0.0",
      "pressure": "1005",
      "vis": "11",
      "cloud": "100",
      "dew": "13"
    },
    "today": {
      "fxDate": "2025-05-30",
      "sunrise": "04:50",
      "sunset": "19:36",
      "moonrise": "07:19",
      "moonset": "23:14",
      "moonPhase": "蛾眉月",
      "moonPhaseIcon": "801",
      "tempMax": "32",
      "tempMin": "22",
      "iconDay": "101",
      "textDay": "多云",
      "iconNight": "151",
      "textNight": "多云",
      "wind360Day": "180",
      "windDirDay": "南风",
      "windScaleDay": "1-3",
      "windSpeedDay": "3",
      "wind360Night": "180",
      "windDirNight": "南风",
      "windScaleNight": "1-3",
      "windSpeedNight": "3",
      "humidity": "43",
      "precip": "0.0",
      "pressure": "1002",
      "vis": "25",
      "cloud": "1",
      "uvIndex": "5"
    }
  }
}
```

#### 4.3 获取**每日天气预报**

- POST {host}/GetDayWeather

##### 4.3.1 请求参数

| 名称       | 位置   | 类型     | 必选        | 说明                                                                                                                        |
|----------|------|--------|-----------|---------------------------------------------------------------------------------------------------------------------------|
| location | body | string | 是         | `location`**(必选)**需要查询地区的[LocationID](https://dev.qweather.com/docs/resource/glossary/#locationid)例如 `location=101010100` |
| lang     | body | string | 否 （默认 zh） | 多语言设置，请阅读[多语言](https://dev.qweather.com/docs/resource/language/)文档，了解我们的多语言是如何工作、如何设置以及数据是否支持多语言                          |
| unit     | body | string | 否（默认 m）   | 数据单位设置，可选值包括`unit=m`（公制单位，默认）和`unit=i`（英制单位）。更多选项和说明参考[度量衡单位](https://dev.qweather.com/docs/resource/unit)。               |
| day      | body | int    | 否（默认3）    | 预报天数，支持最多30天预报，可选值：3,7,10,15,30                                                                                           |

##### 4.3.2 返回示例

```json
{
  "Code": 0,
  "Data": {
    "daily": [
      {
        "fxDate": "2025-05-23",
        "sunrise": "04:54",
        "sunset": "19:30",
        "moonrise": "02:15",
        "moonset": "15:11",
        "moonPhase": "残月",
        "moonPhaseIcon": "807",
        "tempMax": "22",
        "tempMin": "12",
        "iconDay": "104",
        "textDay": "阴",
        "iconNight": "151",
        "textNight": "多云",
        "wind360Day": "0",
        "windDirDay": "北风",
        "windScaleDay": "1-3",
        "windSpeedDay": "3",
        "wind360Night": "270",
        "windDirNight": "西风",
        "windScaleNight": "1-3",
        "windSpeedNight": "3",
        "humidity": "36",
        "precip": "0.0",
        "pressure": "1009",
        "vis": "25",
        "cloud": "6",
        "uvIndex": "6"
      }
    ]
  }
}
```

#### 4.4 获取逐小时**天气预报**

- POST {host}/GetHoursWeather

##### 4.4.1 请求参数

| 名称       | 位置   | 类型     | 必选        | 说明                                                                                                                        |
|----------|------|--------|-----------|---------------------------------------------------------------------------------------------------------------------------|
| location | body | string | 是         | `location`**(必选)**需要查询地区的[LocationID](https://dev.qweather.com/docs/resource/glossary/#locationid)例如 `location=101010100` |
| lang     | body | string | 否 （默认 zh） | 多语言设置，请阅读[多语言](https://dev.qweather.com/docs/resource/language/)文档，了解我们的多语言是如何工作、如何设置以及数据是否支持多语言                          |
| unit     | body | string | 否（默认 m）   | 数据单位设置，可选值包括`unit=m`（公制单位，默认）和`unit=i`（英制单位）。更多选项和说明参考[度量衡单位](https://dev.qweather.com/docs/resource/unit)。               |
| hours    | body | int    | 否（默认24）   | 预报小时数，支持最多168小时预报 可选值24，72，168                                                                                            |

##### 4.4.2 返回示例

```json
{
  "Code": 0,
  "Data": {
    "hours": [
      {
        "fxTime": "2025-06-17T12:00+08:00",
        "temp": "32",
        "icon": "100",
        "text": "晴",
        "wind360": "145",
        "windDir": "东南风",
        "windScale": "1-3",
        "windSpeed": "9",
        "humidity": "38",
        "pop": "0",
        "precip": "0.0",
        "pressure": "994",
        "cloud": "60",
        "dew": "15"
      }
    ]
  }
}
```

#### 4.5 获取热门城市信息

- POST {host}/GeHotCityInfo

##### 4.5.1 请求参数

| 名称     | 位置   | 类型     | 必选        | 说明                                                                                                                                            |
|--------|------|--------|-----------|-----------------------------------------------------------------------------------------------------------------------------------------------|
| lang   | body | string | 否 （默认 zh） | 多语言设置，请阅读[多语言](https://dev.qweather.com/docs/resource/language/)文档，了解我们的多语言是如何工作、如何设置以及数据是否支持多语言                                              |
| range  | body | string | 否         | 搜索范围，可设定只在某个国家或地区范围内进行搜索，国家和地区名称需使用[ISO 3166 所定义的国家代码](https://dev.qweather.com/docs/resource/glossary/#iso-3166)。如果不设置此参数，搜索范围将在所有城市。例如 `cn` |
| number | body | int    | 否（默认 1）   | 返回结果的数量，取值范围1-20，默认返回1个结果                                                                                                                     |

##### 4.5.2 返回示例
```json
{
    "Code": 0,
    "Data": {
        "topCityList": [
            {
                "name": "北京",
                "id": "101010100",
                "lat": "39.90499",
                "lon": "116.40529",
                "adm2": "北京",
                "adm1": "北京市",
                "country": "中国",
                "tz": "Asia/Shanghai",
                "utcOffset": "+08:00",
                "isDst": "0",
                "type": "city",
                "rank": "10",
                "fxLink": "https://www.qweather.com/weather/beijing-101010100.html"
            }
        ]
    }
}
```

#### 4.6 获取实时空气质量

- POST {host}/GetAirQualityData

##### 4.6.1 请求参数

| 名称        | 位置   | 类型     | 必选        | 说明                                                                                               |
|-----------|------|--------|-----------|--------------------------------------------------------------------------------------------------|
| latitude  | body | string | 是         | 纬度参数，十进制，最多支持小数点后两位。例如 39.92                                                                     |
| longitude | body | string | 是         | 经度参数。十进制，最多支持小数点后两位。例如 116.41                                                                    |
| lang      | body | string | 否 （默认 zh） | 多语言设置，请阅读[多语言](https://dev.qweather.com/docs/resource/language/)文档，了解我们的多语言是如何工作、如何设置以及数据是否支持多语言 |

##### 4.6.2 返回示例
```json
{
    "Code": 0,
    "Data": {
        "air_quality": {
            "metadata": {
                "tag": "abc93568f9d6538572ea790595d863d64468d26998a14de4e26d90e003ffa9a0"
            },
            "indexes": [
                {
                    "code": "cn-mee",
                    "name": "AQI (CN)",
                    "aqi": 211,
                    "aqiDisplay": "211",
                    "level": "5",
                    "category": "重度污染",
                    "color": {
                        "red": 153,
                        "green": 0,
                        "blue": 76,
                        "alpha": 1
                    },
                    "primaryPollutant": {
                        "code": "pm2p5",
                        "name": "PM 2.5",
                        "fullName": "颗粒物（粒径小于等于2.5µm）"
                    },
                    "health": {
                        "effect": "心脏病和肺病患者症状显著加剧，运动耐受力降低，健康人群普遍出现症状。",
                        "advice": {
                            "generalPopulation": "一般人群减少户外运动。",
                            "sensitivePopulation": "儿童、老年人和心脏病、肺病患者应停留在室内，停止户外运动。"
                        }
                    }
                }
            ],
            "pollutants": [
                {
                    "code": "pm2p5",
                    "name": "PM 2.5",
                    "fullName": "颗粒物（粒径小于等于2.5µm）",
                    "concentration": {
                        "value": 161,
                        "unit": "μg/m³"
                    },
                    "subIndexes": [
                        {
                            "code": "cn-mee",
                            "aqi": 211,
                            "aqiDisplay": "211"
                        }
                    ]
                }
            ],
            "stations": [
                {
                    "id": "P56601",
                    "name": "丰台云岗"
                }
            ]
        }
    }
}
```

#### 4.7 获取空气质量小时预报
- POST {host}/GetAirQualityHourlyData

##### 4.7.1 请求参数

| 名称        | 位置   | 类型     | 必选        | 说明                                                                                               |
|-----------|------|--------|-----------|--------------------------------------------------------------------------------------------------|
| latitude  | body | string | 是         | 纬度参数，十进制，最多支持小数点后两位。例如 39.92                                                                     |
| longitude | body | string | 是         | 经度参数。十进制，最多支持小数点后两位。例如 116.41                                                                    |
| lang      | body | string | 否 （默认 zh） | 多语言设置，请阅读[多语言](https://dev.qweather.com/docs/resource/language/)文档，了解我们的多语言是如何工作、如何设置以及数据是否支持多语言 |

##### 4.7.2 返回示例
```json
{
    "Code": 0,
    "Data": {
        "air_quality_h": {
            "metadata": {
                "tag": "22d466342366fed65f31fd1cc2c310bc226baf38682abf453d26f4321f5008ea"
            },
            "hours": [
                {
                    "forecastTime": "2025-12-18T17:00+08:00",
                    "indexes": [
                        {
                            "code": "cn-mee",
                            "name": "AQI (CN)",
                            "aqi": 156,
                            "aqiDisplay": "156",
                            "level": "4",
                            "category": "中度污染",
                            "color": {
                                "red": 255,
                                "green": 0,
                                "blue": 0,
                                "alpha": 1
                            },
                            "primaryPollutant": {
                                "code": "pm10",
                                "name": "PM 10",
                                "fullName": "颗粒物（粒径小于等于10µm）"
                            },
                            "health": {
                                "effect": "进一步加剧易感人群症状，可能对健康人群心脏、呼吸系統有影响。",
                                "advice": {
                                    "generalPopulation": "一般人群适量减少户外运动。",
                                    "sensitivePopulation": "儿童、老年人及心脏病、呼吸系统疾 病患者避免长时间、高强度的户外锻练。"
                                }
                            }
                        }
                    ],
                    "pollutants": []
                }
            ]
        }
    }
}
```

#### 4.8 获取空气质量每日预报

- POST {host}/GetAirQualityDailyData

##### 4.8.1 请求参数

| 名称        | 位置   | 类型     | 必选        | 说明                                                                                               |
|-----------|------|--------|-----------|--------------------------------------------------------------------------------------------------|
| latitude  | body | string | 是         | 纬度参数，十进制，最多支持小数点后两位。例如 39.92                                                                     |
| longitude | body | string | 是         | 经度参数。十进制，最多支持小数点后两位。例如 116.41                                                                    |
| lang      | body | string | 否 （默认 zh） | 多语言设置，请阅读[多语言](https://dev.qweather.com/docs/resource/language/)文档，了解我们的多语言是如何工作、如何设置以及数据是否支持多语言 |

##### 4.8.2 返回示例
```json
{
    "Code": 0,
    "Data": {
        "air_quality_d": {
            "metadata": {
                "tag": "1c8d893b1267291afaf587de9661f6a5dca206aa10df306ef448be66d534d902"
            },
            "days": [
                {
                    "forecastStartTime": "2025-12-18T00:00+08:00",
                    "forecastEndTime": "2025-12-19T00:00+08:00",
                    "indexes": [
                        {
                            "code": "cn-mee",
                            "name": "AQI (CN)",
                            "aqi": 175,
                            "aqiDisplay": "175",
                            "level": "4",
                            "category": "中度污染",
                            "color": {
                                "red": 255,
                                "green": 0,
                                "blue": 0,
                                "alpha": 1
                            },
                            "primaryPollutant": {
                                "code": "pm10",
                                "name": "PM 10",
                                "fullName": "颗粒物（粒径小于等于10µm）"
                            },
                            "health": {
                                "effect": "进一步加剧易感人群症状，可能对健康人群心脏、呼吸系統有影响。",
                                "advice": {
                                    "generalPopulation": "一般人群适量减少户外运动。",
                                    "sensitivePopulation": "儿童、老年人及心脏病、呼吸系统疾 病患者避免长时间、高强度的户外锻练。"
                                }
                            }
                        }
                    ],
                    "pollutants": []
                }
            ]
        }
    }
}
```

#### 4.9 获取天气指数预报

- POST {host}/GetWeatherIndexData

##### 4.9.1 请求参数

| 名称       | 位置   | 类型     | 必选        | 说明                                                                                                                                               |
|----------|------|--------|-----------|--------------------------------------------------------------------------------------------------------------------------------------------------|
| location | body | string | 是         | `location`**(必选)**需要查询地区的[LocationID](https://dev.qweather.com/docs/resource/glossary/#locationid)例如 `101010100` 或者 `116.41,39.92`               |
| days     | body | string | 是         | 预报天数，支持最多3天预报，可选值：`1d`,`2d`,`3d`                                                                                                                 |
| type     | body | string | 是         | 生活指数的类型ID，包括洗车指数、穿衣指数、钓鱼指数等。可以一次性获取多个类型的生活指数，多个类型用英文,分割。例如type=3,5。具体生活指数的ID和等级参考[天气指数信息](https://dev.qweather.com/docs/resource/indices-info/)。 |
| lang     | body | string | 否 （默认 zh） | 多语言设置，请阅读[多语言](https://dev.qweather.com/docs/resource/language/)文档，了解我们的多语言是如何工作、如何设置以及数据是否支持多语言                                                 |

##### 4.9.2 返回示例
```json
{
    "Code": 0,
    "Data": {
        "weather_index": {
            "code": "200",
            "updateTime": "2025-12-18T16:14+08:00",
            "fxLink": "https://www.qweather.com/indices/dongcheng-101011600.html",
            "daily": [
                {
                    "date": "2025-12-18",
                    "type": "1",
                    "name": "运动指数",
                    "level": "3",
                    "category": "较不宜",
                    "text": "有扬沙或浮尘，建议适当停止户外运动，选择在室内进行运动，以避免吸入更多沙尘，有损健康。"
                },
                {
                    "date": "2025-12-18",
                    "type": "2",
                    "name": "洗车指数",
                    "level": "4",
                    "category": "不宜",
                    "text": "不宜洗车，未来24小时内有霾，如果在此期间洗车，会弄脏您的爱车。"
                },
                {
                    "date": "2025-12-18",
                    "type": "3",
                    "name": "穿衣指数",
                    "level": "2",
                    "category": "冷",
                    "text": "天气冷，建议着棉服、羽绒服、皮夹克加羊毛衫等冬季服装。年老体弱者宜着厚棉衣、冬大衣或厚羽绒服。"
                }
            ],
            "refer": {
                "sources": [
                    "QWeather"
                ],
                "license": [
                    "QWeather Developers License"
                ]
            }
        }
    }
}
```

### 五、应用市场接口

#### 5.1 获取热门应用列表

- POST {host}/GetHotAppList

##### 5.1.1 请求参数

| 名称      | 位置   | 类型  | 必选 | 说明                             |
|---------|------|-----|----|--------------------------------|
| module  | body | int | 是  | 应用模块ID                         |
| topType | body | int | 否  | default:0，0：免费榜单，1：收费榜单，2：收入榜单 |
| num     | body | int | 否  | default:4，查询榜单排名前个数            |

##### 5.1.2 响应参数

| 名称        | 说明           |
|-----------|--------------|
| appid     | APP ID       |
| rank      | app榜单排名      |
| name      | app名称        |
| icon      | app图标        |
| downloads | app下载次数      |
| score     | app评分        |
| link      | app主页链接或下载链接 |
| size      | app大小，单位字节   |
| md5       | app下载文件md5   |

##### 5.1.3 返回示例

```shell
curl --location 'http://192.168.1.122:10860/GetHotAppList' \
--header 'Content-Type: application/x-www-form-urlencoded' \
--data-urlencode 'module=8'
```

```json
{
  "Code": 0,
  "Data": [
    {
      "appid": "test",
      "rank": 1,
      "name": "xxxxxx",
      "icon": "http://192.168.113.129:10085/policy/apps/1750238469801453135.png",
      "downloads": 1000000000,
      "score": 0,
      "app_source": 1,
      "link": "http://192.168.113.129:10085/policy/apk/pingtoolspro4.66.apk",
      "size": 8708140,
      "md5": "e6fa4e8e3204d201dc726a2a5d16e7b5"
    },
    {
      "appid": "com.tdr3.hs.android",
      "rank": 2,
      "name": "HotSchedules",
      "icon": "https://play-lh.googleusercontent.com/cudBRDzsvi50wundWmjnvvaotvejOERDJP4XDur6VtmeiI3aBdGEYmqNVc3Knev5BA=s64-rw",
      "downloads": 0,
      "score": 0,
      "app_source": 0,
      "link": "https://play.google.com/store/apps/details?id=com.tdr3.hs.android",
      "size": 0,
      "md5": ""
    },
    {
      "appid": "com.openai.chatgpt",
      "rank": 3,
      "name": "ChatGPT",
      "icon": "https://play-lh.googleusercontent.com/lmG9HlI0awHie0cyBieWXeNjpyXvHPwDBb8MNOVIyp0P8VEh95AiBHtUZSDVR3HLe3A=s64-rw",
      "downloads": 0,
      "score": 4.8,
      "app_source": 0,
      "link": "https://play.google.com/store/apps/details?id=com.openai.chatgpt",
      "size": 0,
      "md5": ""
    },
    {
      "appid": "com.google.android.apps.subscriptions.red",
      "rank": 4,
      "name": "Google One",
      "icon": "https://play-lh.googleusercontent.com/B5AENJqFOd91t5cWZLTQbVUm7iDWzYVM1n0Pe2RI_46dhlWMtVAUBioUvy4YMXWdwA=s64-rw",
      "downloads": 0,
      "score": 4.2,
      "app_source": 0,
      "link": "https://play.google.com/store/apps/details?id=com.google.android.apps.subscriptions.red",
      "size": 0,
      "md5": ""
    }
  ]
}

```

#### 5.2 获取热门应用列表

- POST {host}/V1/apps/GetHotAppList

##### 5.2.1 请求参数

| 名称      | 位置   | 类型     | 必选        | 说明    |
|---------|------|--------|-----------|-------|
| module  | body | int    | 是         | 模块id  |
| channel | body | string | 否         | 渠道号   |
| region  | body | string | 否 （默认 CN） | 国家或地区 |
| lang    | body | string | 否 （默认 zh） | 语言    |
| num     | body | int    | 否 （默认4条）  | 数量    |

##### 5.2.2 响应参数

| 名称        | 说明           |
|-----------|--------------|
| appid     | APP ID       |
| rank      | app榜单排名      |
| name      | app名称        |
| icon      | app图标        |
| downloads | app下载次数      |
| score     | app评分        |
| link      | app主页链接或下载链接 |
| size      | app大小，单位字节   |
| md5       | app下载文件md5   |

##### 5.2.3 返回示例

```shell
curl --location 'http://192.168.1.122:10860/V1/apps/GetHotAppList' \
--header 'Content-Type: application/x-www-form-urlencoded' \
--data-urlencode 'module=4' \
--data-urlencode 'channel=0BHLRNZ0' \
--data-urlencode 'region=SG' \
--data-urlencode 'lang=en'
```

```json
{
  "Code": 0,
  "Data": [
    {
      "appid": "test",
      "rank": 1,
      "name": "xxxxxx",
      "icon": "http://192.168.113.129:10085/policy/apps/1750238469801453135.png",
      "downloads": 1000000000,
      "score": 0,
      "app_source": 1,
      "link": "http://192.168.113.129:10085/policy/apk/pingtoolspro4.66.apk",
      "size": 8708140,
      "md5": "e6fa4e8e3204d201dc726a2a5d16e7b5"
    },
    {
      "appid": "com.tdr3.hs.android",
      "rank": 2,
      "name": "HotSchedules",
      "icon": "https://play-lh.googleusercontent.com/cudBRDzsvi50wundWmjnvvaotvejOERDJP4XDur6VtmeiI3aBdGEYmqNVc3Knev5BA=s64-rw",
      "downloads": 0,
      "score": 0,
      "app_source": 0,
      "link": "https://play.google.com/store/apps/details?id=com.tdr3.hs.android",
      "size": 0,
      "md5": ""
    },
    {
      "appid": "com.openai.chatgpt",
      "rank": 3,
      "name": "ChatGPT",
      "icon": "https://play-lh.googleusercontent.com/lmG9HlI0awHie0cyBieWXeNjpyXvHPwDBb8MNOVIyp0P8VEh95AiBHtUZSDVR3HLe3A=s64-rw",
      "downloads": 0,
      "score": 4.8,
      "app_source": 0,
      "link": "https://play.google.com/store/apps/details?id=com.openai.chatgpt",
      "size": 0,
      "md5": ""
    },
    {
      "appid": "com.google.android.apps.subscriptions.red",
      "rank": 4,
      "name": "Google One",
      "icon": "https://play-lh.googleusercontent.com/B5AENJqFOd91t5cWZLTQbVUm7iDWzYVM1n0Pe2RI_46dhlWMtVAUBioUvy4YMXWdwA=s64-rw",
      "downloads": 0,
      "score": 4.2,
      "app_source": 0,
      "link": "https://play.google.com/store/apps/details?id=com.google.android.apps.subscriptions.red",
      "size": 0,
      "md5": ""
    }
  ]
}
```

### 六、H5游戏相关接口

#### 6.1 获取推荐游戏

- POST {host}/GetRecommendGames

##### 6.1.1 请求参数

- 无

##### 6.1.2 返回示例

```json
{
  "Code": 0,
  "Data": [
    {
      "id": 487,
      //名字
      "name": "CarRaceMaster",
      //图标
      "icon": "https://www.gameboxcn.xyz/upload/logo/2.png",
      //游戏链接
      "url": "http://192.168.1.30:10900/detail.html?id=487",
      "weight": 999,
      "status": 1
    },
    {
      "id": 488,
      "name": "Color Line",
      "icon": "https://www.gameboxcn.xyz/upload/logo/3.png",
      "url": "http://192.168.1.30:10900/detail.html?id=488",
      "weight": 999,
      "status": 1
    },
    {
      "id": 489,
      "name": "FrozenHoneyAsmr",
      "icon": "https://www.gameboxcn.xyz/upload/logo/4.png",
      "url": "http://192.168.1.30:10900/detail.html?id=489",
      "weight": 999,
      "status": 1
    },
    {
      "id": 490,
      "name": "HeroShooter3D",
      "icon": "https://www.gameboxcn.xyz/upload/logo/5.png",
      "url": "http://192.168.1.30:10900/detail.html?id=490",
      "weight": 999,
      "status": 1
    },
    {
      "id": 491,
      "name": "MotorHeroOnline",
      "icon": "https://www.gameboxcn.xyz/upload/logo/6.png",
      "url": "http://192.168.1.30:10900/detail.html?id=491",
      "weight": 999,
      "status": 1
    },
    {
      "id": 492,
      "name": "PaperFoldMaster",
      "icon": "https://www.gameboxcn.xyz/upload/logo/8.png",
      "url": "http://192.168.1.30:10900/detail.html?id=492",
      "weight": 999,
      "status": 1
    },
    {
      "id": 493,
      "name": "PaperFoldMaster",
      "icon": "https://www.gameboxcn.xyz/upload/logo/8.png",
      "url": "http://192.168.1.30:10900/detail.html?id=493",
      "weight": 999,
      "status": 1
    },
    {
      "id": 494,
      "name": "PhoneCaseDIY4",
      "icon": "https://www.gameboxcn.xyz/upload/logo/9.png",
      "url": "http://192.168.1.30:10900/detail.html?id=494",
      "weight": 999,
      "status": 1
    }
  ]
}
```

#### 6.2 获取推荐游戏

- POST {host}/V1/game/GetRecommendGames

##### 6.2.1 请求参数

| 名称      | 位置   | 类型     | 必选        | 说明    |
|---------|------|--------|-----------|-------|
| module  | body | int    | 是         | 模块id  |
| channel | body | string | 否         | 渠道号   |
| region  | body | string | 否 （默认 CN） | 国家或地区 |
| lang    | body | string | 否 （默认 zh） | 语言    |
| num     | body | int    | 否 （默认5条）  | 数量    |

##### 6.2.2 返回示例

```shell
curl --location 'http://192.168.1.89:10860/V1/game/GetRecommendGames' \
--header 'Content-Type: application/x-www-form-urlencoded' \
--data-urlencode 'module=6' \
--data-urlencode 'channel=0BHLRNZ0' \
--data-urlencode 'region=SG' \
--data-urlencode 'lang=en' \
--data-urlencode 'num='
```
```json
{
    "Code": 0,
    "Data": [
        {
            "id": 447,
            "name": "Watermelon Match",
            "icon": "https://www.gameboxcn.xyz/Watermelon-Match/miniplay_resource/icon_152x152.png",
            "url": "https://www.gameboxcn.xyz/Watermelon-Match/index.html",
            "weight": 33
        },
        {
            "id": 507,
            "name": "Bottle_Flip_3D",
            "icon": "https://www.gameboxcn.xyz/upload/logo/1.png",
            "url": "https://www.gameboxcn.xyz/Bottle_Flip_3D/",
            "weight": 22
        },
        {
            "id": 506,
            "name": "Smiley-Glass",
            "icon": "https://www.gameboxcn.xyz/upload/20240729/1722218131609289174.png",
            "url": "https://www.gameboxcn.xyz/Smiley-Glass/",
            "weight": 11
        }
    ]
}
```

### 七、模块配置接口

#### 7.1 获取模块配置

- POST {host}/ModuleConfigList

##### 7.1.1 请求参数

| 名称   | 位置 | 类型     | 必选           | 说明            |
|------| ---- |--------| -------------- |---------------|
| lang | body | string | 是 | 语言类型（默认英文 en） |

##### 7.1.2 返回参数

| 字段          | 类型     | 说明                                                                                |
|-------------|--------|-----------------------------------------------------------------------------------|
| id          | int    | 模块ID                                                                              |
| category_id | int    | 模块分类唯一标识                                                                          |
| name        | string | 模块名称                                                                              |
| download_url        | string | 下载链接                                                                              |
| html_url        | string | 网页链接                                                                              |
| redirect_type        | int    | 跳转类型，可选值  <br/>1-APP   <br/>2-浏览器   <br/>3-内嵌网页   <br/>4-小程序   <br/>5-google play |
| width        | double | 内嵌网页大小限制，宽                                                                        |
| height        | double    | 内嵌网页大小限制，高                                                                        |
| weight        | int    | 排序                                                                                |

| category_id | 说明   |
|-------------|------|
| 1           | 新闻资讯 |
| 2           | 股票   |
| 3           | 天气   |
| 4           | 应用市场 |
| 5           | 星座   |
| 6           | H5游戏 |
| 7           | 小程序  |
| 8           | 内嵌网页 |

##### 7.1.3 返回示例

```json
{
  "Code": 0,
  "Data": [
    {
      //模块ID
      "id": 1,
      "name": "新闻资讯",
      //模块分类唯一标识
      "category_id": 1,
      //下载链接
      "download_url": "",
      //网页链接
      "html_url": "https://h5news.adcsnx.com",
      //跳转类型 1-APP  2-网页  3-内嵌网页  4-小程序
      "redirect_type": 2,
      //内嵌网页大小限制，宽
      "width": 100.6,
      //内嵌网页大小限制，高
      "height": 50.9,
      //排序
      "weight": 100
    },
    {
      "id": 2,
      "name": "股票",
      //分类唯一标识
      "category_id": 2,
      "download_url": "http://www.abc.com",
      "html_url": "http://www.abc.com",
      "redirect_type": 1,
      "width": 0,
      "height": 0,
      "weight": 10
    },
    {
      "id": 3,
      "name": "天气",
      //分类唯一标识
      "category_id": 3,
      "download_url": "http://www.abc.com",
      "html_url": "http://www.abc.com",
      "redirect_type": 1,
      "width": 0,
      "height": 0,
      "weight": 10
    },
    {
      "id": 4,
      "name": "应用市场",
      //分类唯一标识
      "category_id": 4,
      "download_url": "http://www.abc.com",
      "html_url": "http://www.abc.com",
      "redirect_type": 1,
      "width": 0,
      "height": 0,
      "weight": 10
    },
    {
      "id": 5,
      "name": "星座",
      //分类唯一标识
      "category_id": 5,
      "download_url": "http://www.abc.com",
      "html_url": "http://www.abc.com",
      "redirect_type": 1,
      "width": 0,
      "height": 0,
      "weight": 10
    },
    {
      "id": 6,
      "name": "H5游戏",
      //分类唯一标识
      "category_id": 6,
      "download_url": "",
      "html_url": "https://h5games.adcsnx.com",
      "redirect_type": 2,
      "width": 0,
      "height": 0,
      "weight": 10
    },
    {
      "id": 8,
      "name": "小程序",
      //分类唯一标识
      "category_id": 7,
      "download_url": "",
      "html_url": "",
      "redirect_type": 4,
      "width": 0,
      "height": 0,
      "weight": 10
    }
  ]
}
```

#### 7.2 获取模块信息

- POST {host}/ModuleConfigInfo

##### 7.2.1 请求参数

| 名称        | 位置 | 类型  | 必选           | 说明   |
|-----------| ---- |-----| -------------- |------|
| module_id | body | int | 是 | 模块id |

##### 7.2.2 返回参数

| 字段          | 类型     | 说明                                                                                |
|-------------|--------|-----------------------------------------------------------------------------------|
| html_url        | string | 网页链接                                                                              |
| redirect_type        | int    | 跳转类型，可选值  <br/>1-APP   <br/>2-浏览器   <br/>3-内嵌网页   <br/>4-小程序   <br/>5-google play |

##### 7.2.3 返回示例
```json
{
    "Code": 0,
    "Data": {
        "html_url": "https://www.qq.com",
        "redirect_type": 3
    }
}
```

#### 7.3 获取模块配置

- POST {host}/V1/module/ModuleConfigList

##### 7.3.1 请求参数

| 名称      | 位置   | 类型     | 必选        | 说明    |
|---------|------|--------|-----------|-------|
| channel | body | string | 否         | 渠道号   |
| region  | body | string | 否 （默认 CN） | 国家或地区 |
| lang    | body | string | 否 （默认 zh） | 语言    |

##### 7.3.2 返回参数

| 字段            | 类型     | 说明                                                                                |
|---------------|--------|-----------------------------------------------------------------------------------|
| id            | int    | 模块ID                                                                              |
| category_id   | int    | 模块分类唯一标识                                                                          |
| name          | string | 模块名称                                                                              |
| download_url  | string | 下载链接                                                                              |
| html_url      | string | 网页链接                                                                              |
| redirect_type | int    | 跳转类型，可选值  <br/>1-APP   <br/>2-浏览器   <br/>3-内嵌网页   <br/>4-小程序   <br/>5-google play |
| width         | double | 内嵌网页大小限制，宽                                                                        |
| height        | double | 内嵌网页大小限制，高                                                                        |
| weight        | int    | 排序                                                                                |

| category_id | 说明   |
|-------------|------|
| 1           | 新闻资讯 |
| 2           | 股票   |
| 3           | 天气   |
| 4           | 应用市场 |
| 5           | 星座   |
| 6           | H5游戏 |
| 7           | 小程序  |
| 8           | 内嵌网页 |

##### 7.3.3 返回示例

```json
{
  "Code": 0,
  "Data": [
    {
      //模块ID
      "id": 1,
      "name": "新闻资讯",
      //模块分类唯一标识
      "category_id": 1,
      //下载链接
      "download_url": "",
      //网页链接
      "html_url": "https://h5news.adcsnx.com",
      //跳转类型 1-APP  2-网页  3-内嵌网页  4-小程序
      "redirect_type": 2,
      //内嵌网页大小限制，宽
      "width": 100.6,
      //内嵌网页大小限制，高
      "height": 50.9,
      //排序
      "weight": 100
    },
    {
      "id": 2,
      "name": "股票",
      //分类唯一标识
      "category_id": 2,
      "download_url": "http://www.abc.com",
      "html_url": "http://www.abc.com",
      "redirect_type": 1,
      "width": 0,
      "height": 0,
      "weight": 10
    },
    {
      "id": 3,
      "name": "天气",
      //分类唯一标识
      "category_id": 3,
      "download_url": "http://www.abc.com",
      "html_url": "http://www.abc.com",
      "redirect_type": 1,
      "width": 0,
      "height": 0,
      "weight": 10
    },
    {
      "id": 4,
      "name": "应用市场",
      //分类唯一标识
      "category_id": 4,
      "download_url": "http://www.abc.com",
      "html_url": "http://www.abc.com",
      "redirect_type": 1,
      "width": 0,
      "height": 0,
      "weight": 10
    },
    {
      "id": 5,
      "name": "星座",
      //分类唯一标识
      "category_id": 5,
      "download_url": "http://www.abc.com",
      "html_url": "http://www.abc.com",
      "redirect_type": 1,
      "width": 0,
      "height": 0,
      "weight": 10
    },
    {
      "id": 6,
      "name": "H5游戏",
      //分类唯一标识
      "category_id": 6,
      "download_url": "",
      "html_url": "https://h5games.adcsnx.com",
      "redirect_type": 2,
      "width": 0,
      "height": 0,
      "weight": 10
    },
    {
      "id": 8,
      "name": "小程序",
      //分类唯一标识
      "category_id": 7,
      "download_url": "",
      "html_url": "",
      "redirect_type": 4,
      "width": 0,
      "height": 0,
      "weight": 10
    }
  ]
}
```

#### 7.4 获取配置项

- POST {host}/ModuleConfigOption

##### 7.4.1 请求参数

| 名称 | 位置 | 类型 | 必选 | 说明 |
| ---- | ---- | ---- | ---- | ---- |

##### 7.4.2 返回参数

| 字段       | 类型   | 说明     |
| ---------- | ------ | -------- |
| search_url | string | 搜索地址 |

##### 7.4.3 返回示例

```json
{
    "Code": 0,
    "Data": {
        "search_url": "www.baidu.com"
    }
}
```

#### 7.5 获取发现模块列表

- POST {host}/V1/discover/DiscoverList

##### 7.5.1 请求参数

| 名称      | 位置   | 类型     | 必选        | 说明    |
|---------|------|--------|-----------|-------|
| module  | body | int    | 是         | 模块id  |
| channel | body | string | 否         | 渠道号   |
| region  | body | string | 否 （默认 CN） | 国家或地区 |
| lang    | body | string | 否 （默认 zh） | 语言    |
| num     | body | int    | 否 （默认2条）  | 数量    |

##### 7.5.2 响应参数

| 名称        | 说明     |
|-----------|--------|
| module_id | 子模块id  |
| name      | 模块名称   |
| weight    | 排名权重   |

##### 7.5.3 返回示例

```shell
curl --location 'http://192.168.1.89:10860/V1/discover/DiscoverList' \
--header 'Content-Type: application/x-www-form-urlencoded' \
--data-urlencode 'module=13' \
--data-urlencode 'channel=0BHLRNZ0' \
--data-urlencode 'region=SG' \
--data-urlencode 'lang=en'
```

```json
{
    "Code": 0,
    "Data": [
        {
            "module_id": 5,
            "name": "星座",
            "html_url": "https://h5horoscope.6754.top/Horoscope/LIBRA",
            "weight": 33
        },
        {
            "module_id": 3,
            "name": "天气",
            "html_url": "https://www.qq.com",
            "weight": 11
        }
    ]
}
```

#### 7.6 获取标签内容列表
获取所有语言的标签内容翻译列表

- POST {host}/V1/tag_content/TagContentList

##### 7.6.1 请求参数

无

##### 7.6.2 响应参数

| 名称                | 说明     |
|-------------------|--------|
| name              | 标签名称   |
| lang              | 标签语言   |
| content_translate | 标签内容翻译 |

##### 7.6.3 返回示例

```shell
curl --location 'http://192.168.1.228:10860/V1/tag_content/TagContentList' \
--header 'Content-Type: application/x-www-form-urlencoded' 
```

```json
{
  "Code": 0,
  "Data": {
    "ar": [
      {
        "name": "overlay_permission_title",
        "lang": "ar",
        "content_translate": "إذن النافذة العائمة"
      },{
        "name": "overlay_permission_message",
        "lang": "ar",
        "content_translate": "يرجى السماح بعرضه فوق التطبيقات الأخرى، فهذه ميزة أساسية في هذا التطبيق."
      }
    ]
  }
}
```

#### 7.7 获取模块搜索配置

- POST {host}/V1/module/GetModuleSearch

##### 7.7.1 请求参数

| 名称      | 位置   | 类型     | 必选        | 说明    |
|---------|------|--------|-----------|-------|
| channel | body | string | 否         | 渠道号   |
| region  | body | string | 否 （默认 CN） | 国家或地区 |
| lang    | body | string | 否 （默认 zh） | 语言    |

##### 7.7.2 返回参数

| 字段            | 类型     | 说明                  |
|---------------|--------|---------------------|
| search_url    | string | 模块搜索URL             |
| redirect_type | int    | 搜索跳转类型，1-浏览器，2-内嵌网页 |

##### 7.7.3 返回示例

```json
{
  "Code": 0,
  "Data": {
    "search_url": "https://www.google.com",
    "redirect_type": 2
  }
}
```

### 八、小程序接口

#### 8.1 获取小程序列表

- POST {host}/GetMiniPrograms

##### 8.1.1 请求参数

- 无

##### 8.1.2 返回参数

| 字段        | 类型     | 说明     |
|-----------|--------|--------|
| name      | string | 名称     |
| app_id    | string | appid  |
| icon      | string | 图标     |
| download  | string | 下载地址   |
| pack_size | int    | 包大小（B） |
| pack_md5  | string | 包文件md5 |

##### 8.1.3 返回示例

```json
{
  "Code": 0,
  "Data": [
    {
      "id": 1,
      "name": "Uni UI",
      "app_id": "__UNI__004632F",
      "icon": "https://www.adcsnx.com/policy/logo/1750320191000638366.png",
      "download": "https://www.adcsnx.com/policy/program/1750320405341109729.wgt",
      "pack_size": 1060760,
      "pack_md5": "c6c7d557b211c6eb4865b3a225213239",
      "weight": 100
    },
    {
      "id": 2,
      "name": "ThorUI",
      "app_id": "__UNI__A7EC97A",
      "icon": "https://www.adcsnx.com/policy/logo/1750320460657270597.png",
      "download": "https://www.adcsnx.com/policy/program/1750320470719289513.wgt",
      "pack_size": 2794345,
      "pack_md5": "6d5198a146400d422dd4671303ec16b7",
      "weight": 99
    }
  ]
}
```

#### 8.2 获取小程序列表

- POST {host}/V1/mini_program/GetMiniPrograms

##### 8.2.1 请求参数

| 名称      | 位置   | 类型     | 必选        | 说明    |
|---------|------|--------|-----------|-------|
| module  | body | int    | 是         | 模块id  |
| channel | body | string | 否         | 渠道号   |
| region  | body | string | 否 （默认 CN） | 国家或地区 |
| lang    | body | string | 否 （默认 zh） | 语言    |
| num     | body | int    | 否 （默认5条）  | 数量    |


##### 8.2.2 返回参数

| 字段        | 类型     | 说明     |
|-----------|--------|--------|
| name      | string | 名称     |
| app_id    | string | appid  |
| icon      | string | 图标     |
| download  | string | 下载地址   |
| pack_size | int    | 包大小（B） |
| pack_md5  | string | 包文件md5 |

##### 8.2.3 返回示例

```json
{
    "Code": 0,
    "Data": [
        {
            "id": 2,
            "name": "ThorUI",
            "app_id": "__UNI__A7EC97A",
            "icon": "https://www.adcsnx.com/policy/logo/1750320460657270597.png",
            "download": "https://www.adcsnx.com/policy/program/1750320470719289513.wgt",
            "pack_size": 2794340,
            "pack_md5": "6d5198a146400d422dd4671303ec16b7",
            "weight": 5
        },
        {
            "id": 1,
            "name": "Uni UI",
            "app_id": "__UNI__004632F",
            "icon": "https://www.adcsnx.com/policy/logo/1750320191000638366.png",
            "download": "https://www.adcsnx.com/policy/program/1750320405341109729.wgt",
            "pack_size": 1060760,
            "pack_md5": "c6c7d557b211c6eb4865b3a225213239",
            "weight": 3
        }
    ]
}
```

### 九、轮播图接口

#### 9.1 获取轮播图列表

- POST {host}/V1/viewpager/GetViewpagerList

##### 9.1.1 请求参数

| 名称      | 位置   | 类型     | 必选        | 说明    |
|---------|------|--------|-----------|-------|
| module  | body | int    | 是         | 模块id  |
| channel | body | string | 否         | 渠道号   |
| region  | body | string | 否 （默认 CN） | 国家或地区 |
| lang    | body | string | 否 （默认 zh） | 语言    |
| num     | body | int    | 否 （默认5条）  | 数量    |

##### 9.1.2 响应参数

| 名称        | 说明     |
|-----------|--------|
| name      | 轮播图名称  |
| weight    | 排名权重   |
| link      | 图片链接   |
| jump_link | 图片跳转链接 |

##### 9.1.3 返回示例

```shell
curl --location 'http://192.168.1.89:10860/V1/viewpager/GetViewpagerList' \
--header 'Content-Type: application/x-www-form-urlencoded' \
--data-urlencode 'module=12' \
--data-urlencode 'channel=0BHLRNZ0' \
--data-urlencode 'region=SG' \
--data-urlencode 'lang=en'
```

```json
{
  "Code": 0,
  "Data": [
    {
      "appid": "test",
      "rank": 1,
      "name": "xxxxxx",
      "icon": "http://192.168.113.129:10085/policy/apps/1750238469801453135.png",
      "downloads": 1000000000,
      "score": 0,
      "app_source": 1,
      "link": "http://192.168.113.129:10085/policy/apk/pingtoolspro4.66.apk",
      "size": 8708140,
      "md5": "e6fa4e8e3204d201dc726a2a5d16e7b5"
    },
    {
      "appid": "com.tdr3.hs.android",
      "rank": 2,
      "name": "HotSchedules",
      "icon": "https://play-lh.googleusercontent.com/cudBRDzsvi50wundWmjnvvaotvejOERDJP4XDur6VtmeiI3aBdGEYmqNVc3Knev5BA=s64-rw",
      "downloads": 0,
      "score": 0,
      "app_source": 0,
      "link": "https://play.google.com/store/apps/details?id=com.tdr3.hs.android",
      "size": 0,
      "md5": ""
    },
    {
      "appid": "com.openai.chatgpt",
      "rank": 3,
      "name": "ChatGPT",
      "icon": "https://play-lh.googleusercontent.com/lmG9HlI0awHie0cyBieWXeNjpyXvHPwDBb8MNOVIyp0P8VEh95AiBHtUZSDVR3HLe3A=s64-rw",
      "downloads": 0,
      "score": 4.8,
      "app_source": 0,
      "link": "https://play.google.com/store/apps/details?id=com.openai.chatgpt",
      "size": 0,
      "md5": ""
    },
    {
      "appid": "com.google.android.apps.subscriptions.red",
      "rank": 4,
      "name": "Google One",
      "icon": "https://play-lh.googleusercontent.com/B5AENJqFOd91t5cWZLTQbVUm7iDWzYVM1n0Pe2RI_46dhlWMtVAUBioUvy4YMXWdwA=s64-rw",
      "downloads": 0,
      "score": 4.2,
      "app_source": 0,
      "link": "https://play.google.com/store/apps/details?id=com.google.android.apps.subscriptions.red",
      "size": 0,
      "md5": ""
    }
  ]
}
```

### 十、APP版本管理接口

#### 10.1 APP检查版本更新

- POST {host}/V1/app/CheckAppVersion

##### 10.1.1 请求参数

| 名称         | 位置   | 类型     | 必选 | 说明                              |
|------------|------|--------|----|---------------------------------|
| channel    | body | string | 是  | 渠道号                             |
| version    | body | string | 是  | APP当前版本号                        |
| local_time | body | string | 是  | 客户端本地时间，格式：HH:MM:SS 例如：19:00:00 |

##### 10.1.2 响应参数

| 名称           | 说明         |
|--------------|------------|
| version      | 最新版本号      |
| channel      | 渠道号        |
| file_url     | 文件url      |
| file_md5     | 文件md5      |
| size         | 文件大小，单位：字节 |
| publish_time | 发布时间       |

##### 10.1.3 返回示例

```shell
curl --location 'http://192.168.1.228:10860/V1/app/CheckAppVersion' \
--header 'Content-Type: application/x-www-form-urlencoded' \
--data-urlencode 'channel=0BHLRNZ0' \
--data-urlencode 'version=1232' \
--data-urlencode 'local_time=12:00:00'
```

```json
{
  "Code": 0,
  "Data": {
    "version": "12321",
    "channel": "0BHLRNZ0",
    "file_url": "http://192.168.1.229:8082/policy/app_manage/mobile-android-1.7.0.apk",
    "file_md5": "",
    "size": "20804079",
    "publish_time": 1746720000
  }
}
```
注：状态码Code为0时，需要版本更新

#### 10.2 APP检查补丁更新

- POST {host}/V1/app/CheckAppPatch

##### 10.2.1 请求参数

| 名称           | 位置   | 类型     | 必选 | 说明                              |
|--------------|------|--------|----|---------------------------------|
| channel      | body | string | 是  | 渠道号                             |
| version      | body | string | 是  | APP当前版本号                        |
| device_id    | body | string | 是  | 设备ID                            |
| device_model | body | string | 是  | 设备型号                            |
| country_code | body | string | 是  | 国家区域代码                          |
| local_time   | body | string | 是  | 客户端本地时间，格式：HH:MM:SS 例如：19:00:00 |

##### 10.2.2 响应参数

| 名称       | 说明         |
|----------|------------|
| name  | 股票fix      |
| patch_code  | 补丁code     |
| channel_id  | 渠道号        |
| version  | 版本号        |
| file_url | 文件url      |
| file_md5 | 文件md5      |
| size     | 文件大小，单位：字节 |
| create_time       | 添加时间       |

##### 10.2.3 返回示例

```shell
curl --location 'http://192.168.1.228:10860/V1/app/CheckAppPatch' \
--header 'Content-Type: application/x-www-form-urlencoded' \
--data-urlencode 'channel=0BHLRNZ0' \
--data-urlencode 'version=1232' \
--data-urlencode 'device_id=1232' \
--data-urlencode 'device_model=1232' \
--data-urlencode 'country_code=1232' \
--data-urlencode 'local_time=12:00:00'
```

```json
{
  "Code": 0,
  "Data": {
    "name": "股票fix",
    "patch_code": "123456",
    "channel_id": "QW4D35BG",
    "version": "123213",
    "file_url": "app_patch_pkgs/1764144154679743900.jar",
    "file_md5": "d41d8cd98f00b204e9800998ecf8427e",
    "size": "0",
    "create_time": 1764144171
  }
}
```

### 十一、广播电台接口

#### 11.1 获取当地国家地区电台列表

- POST {host}/V1/stations/GetRegionStations

##### 11.1.1 请求参数

| 名称     | 位置   | 类型     | 必选 | 说明           |
|--------|------|--------|----|--------------|
| region | body | string | 是  | 国家地区代码，例如：CN |
| offset | body | int    | 否  | 分页起始位置       |
| limit  | body | int    | 否  | 最多返回电台数量     |

##### 11.1.2 响应参数

| 名称           | 说明        |
|--------------|-----------|
| stationuuid  | 电台uuid    |
| name         | 电台名称      |
| url          | 电台url     |
| url_resolved | 电台解析后的url |
| favicon      | 电台封面图片url |
| tags         | 电台标签      |
| country      | 国家地区      |
| countrycode  | 国家地区代码    |
| state        | 省份或地区     |
| language     | 语言        |
| votes        | 票数        |
| codec        | 流媒体编码     |
| clickcount   | 点击数       |

##### 11.1.3 返回示例

```shell
curl --location 'http://192.168.1.228:10860/V1/stations/GetRegionStations' \
--header 'Content-Type: application/x-www-form-urlencoded' \
--data-urlencode 'region=CN' \
--data-urlencode 'offset=1' \
--data-urlencode 'limit=2'
```

```json
{
  "Code": 0,
  "Data": [
    {
      "stationuuid": "2bf82625-6e78-445d-afff-e51e53c369a9",
      "name": "CCTV-13新闻伴音",
      "url": "https://piccpndali.v.myalicdn.com/audio/cctv13_2.m3u8",
      "url_resolved": "https://piccpndali.v.myalicdn.com/audio/cctv13_2.m3u8",
      "favicon": "https://www.rthk.hk/img/apple-icon-114x114.png",
      "tags": "information,news,public radio",
      "country": "China",
      "countrycode": "CN",
      "state": "",
      "language": "chinese",
      "votes": 12580,
      "codec": "UNKNOWN",
      "clickcount": 450
    },
    {
      "stationuuid": "dc722c5e-21a0-49be-8687-474638c95ca7",
      "name": "凤凰卫视资讯台",
      "url": "http://playtv-live.ifeng.com/live/06OLEEWQKN4_audio.m3u8",
      "url_resolved": "http://playtv-live.ifeng.com/live/06OLEEWQKN4_audio.m3u8",
      "favicon": "https://www.rthk.hk/img/apple-icon-114x114.png",
      "tags": "information,news,public radio",
      "country": "China",
      "countrycode": "CN",
      "state": "",
      "language": "chinese",
      "votes": 10083,
      "codec": "UNKNOWN",
      "clickcount": 677
    }
  ]
}
```

#### 11.2 搜索电台列表

- POST {host}/V1/stations/SearchStations

##### 11.2.1 请求参数

| 名称      | 位置   | 类型     | 必选 | 说明                         |
|---------|------|--------|----|----------------------------|
| keyword | body | string | 是  | 搜索关键字（电台名称\|国家\|省份或地区\|语言） |
| offset  | body | int    | 否  | 分页起始位置                     |
| limit   | body | int    | 否  | 最多返回电台数量                   |

##### 11.2.2 响应参数

| 名称           | 说明        |
|--------------|-----------|
| stationuuid  | 电台uuid    |
| name         | 电台名称      |
| url          | 电台url     |
| url_resolved | 电台解析后的url |
| favicon      | 电台封面图片url |
| tags         | 电台标签      |
| country      | 国家地区      |
| countrycode  | 国家地区代码    |
| state        | 省份或地区     |
| language     | 语言        |
| votes        | 票数        |
| codec        | 流媒体编码     |
| clickcount   | 点击数       |

##### 11.2.3 返回示例

```shell
curl --location 'http://192.168.1.228:10860/V1/stations/SearchStations' \
--header 'Content-Type: application/x-www-form-urlencoded' \
--data-urlencode 'keyword=香港' \
--data-urlencode 'offset=1' \
--data-urlencode 'limit=2'
```

```json
{
  "Code": 0,
  "Data": [
    {
      "stationuuid": "2930da9c-7279-4c16-8574-080074ddf763",
      "name": "香港普通话台",
      "url": "https://rthkaudio6-lh.akamaihd.net/i/radiopth_1@355869/index_56_a-p.m3u8",
      "url_resolved": "https://rthkradiopth-live.akamaized.net/hls/live/2040082/radiopth/master.m3u8",
      "favicon": "https://www.rthk.hk/img/apple-icon-114x114.png",
      "tags": "information,news,public radio",
      "country": "Hong Kong",
      "countrycode": "HK",
      "state": "",
      "language": "chinese",
      "votes": 753,
      "codec": "AAC",
      "clickcount": 18
    },
    {
      "stationuuid": "7c6d8cee-8c48-4895-b960-8103f6373508",
      "name": "香港普通话台",
      "url": "https://rthkradiopth-live.akamaized.net/hls/live/2040082/radiopth/master.m3u8",
      "url_resolved": "https://rthkradiopth-live.akamaized.net/hls/live/2040082/radiopth/master.m3u8",
      "favicon": "https://www.rthk.hk/img/apple-icon-114x114.png",
      "tags": "information,news,public radio",
      "country": "Hong Kong",
      "countrycode": "HK",
      "state": "",
      "language": "chinese",
      "votes": 743,
      "codec": "AAC",
      "clickcount": 7
    }
  ]
}
```

#### 11.3 获取电台国家地区列表

- POST {host}/V1/stations/GetCountries

##### 11.3.1 请求参数

| 名称      | 位置   | 类型     | 必选 | 说明                         |
|---------|------|--------|----|----------------------------|
| offset  | body | int    | 否  | 分页起始位置                     |
| limit   | body | int    | 否  | 最多返回电台数量                   |

##### 11.3.2 响应参数

| 名称            | 说明     |
|---------------|--------|
| country       | 国家地区   |
| country_code  | 国家地区代码 |
| station_count | 电台数量   |

##### 11.3.3 返回示例

```shell
curl --location --request POST 'http://192.168.1.228:10860/V1/stations/GetCountries'
```

```json
{
  "Code": 0,
  "Data": [
    {
      "country": "",
      "country_code": "",
      "station_count": 1306
    },
    {
      "country": "Afghanistan",
      "country_code": "AF",
      "station_count": 129
    },
    {
      "country": "Aland Islands",
      "country_code": "AX",
      "station_count": 2
    },
    {
      "country": "Albania",
      "country_code": "AL",
      "station_count": 44
    },
    {
      "country": "Algeria",
      "country_code": "DZ",
      "station_count": 25
    }
  ]
}
```

#### 11.4 搜索电台信息

- POST {host}/V1/stations/GetStation

##### 11.4.1 请求参数

| 名称           | 位置   | 类型     | 必选 | 说明     |
|--------------|------|--------|----|--------|
| station_uuid | body | string | 是  | 电台UUID |

##### 11.4.2 响应参数

| 名称           | 说明        |
|--------------|-----------|
| stationuuid  | 电台uuid    |
| name         | 电台名称      |
| url          | 电台url     |
| url_resolved | 电台解析后的url |
| favicon      | 电台封面图片url |
| tags         | 电台标签      |
| country      | 国家地区      |
| countrycode  | 国家地区代码    |
| state        | 省份或地区     |
| language     | 语言        |
| votes        | 票数        |
| codec        | 流媒体编码     |
| clickcount   | 点击数       |

##### 11.4.3 返回示例

```shell
curl --location 'http://192.168.1.228:10860/V1/stations/GetStation' \
--header 'Content-Type: application/x-www-form-urlencoded' \
--data-urlencode 'station_uuid=9aebbdea-d291-11e9-a861-52543be04c81'
```

```json
{
  "Code": 0,
  "Data": {
    "stationuuid": "9aebbdea-d291-11e9-a861-52543be04c81",
    "name": "80后音悦台",
    "url": "http://lhttp.qingting.fm/live/20207761/64k.mp3",
    "url_resolved": "http://lhttp.qingting.fm/live/20207761/64k.mp3",
    "favicon": "",
    "tags": "music",
    "country": "China",
    "countrycode": "CN",
    "state": "Honan",
    "language": "chinese",
    "votes": 3089,
    "codec": "MP3",
    "clickcount": 50
  }
}
```

#### 11.5 获取电台模块列表

- POST {host}/V1/stations/GetStationList

##### 11.5.1 请求参数

| 名称      | 位置   | 类型     | 必选 | 说明       |
|---------|------|--------|----|----------|
| module  | body | int    | 是  | 模块id     |
| channel | body | string | 是  | 渠道号      |
| region  | body | string | 是  | 国家或地区    |
| lang    | body | string | 是  | 语言       |
| offset  | body | int    | 否  | 分页起始位置   |
| limit   | body | int    | 否  | 最多返回电台数量 |

##### 11.5.2 响应参数

| 名称           | 说明        |
|--------------|-----------|
| stationuuid  | 电台uuid    |
| name         | 电台名称      |
| url          | 电台url     |
| url_resolved | 电台解析后的url |
| favicon      | 电台封面图片url |
| tags         | 电台标签      |
| country      | 国家地区      |
| countrycode  | 国家地区代码    |
| state        | 省份或地区     |
| language     | 语言        |
| votes        | 票数        |
| codec        | 流媒体编码     |
| clickcount   | 点击数       |
| weight       | 权重        |

##### 11.5.3 返回示例

```shell
curl --location 'http://192.168.1.228:10860/V1/stations/GetStationList' \
--header 'Content-Type: application/x-www-form-urlencoded' \
--data-urlencode 'module=18' \
--data-urlencode 'channel=JKV5A1DP' \
--data-urlencode 'region=CN' \
--data-urlencode 'lang=zh'
```

```json
{
  "Code": 0,
  "Data": [
    {
      "stationuuid": "d0e882c8-66fa-42e9-bed8-781220e79dbc",
      "name": "Life Radio HD",
      "url": "https://www.radioking.com/play/life-radio12",
      "url_resolved": "https://listen.radioking.com/radio/707264/stream/772730",
      "favicon": "http://life-radio.websiteradio.co/upload/design/677d3d8a5ab3a2.12713609.png",
      "tags": "",
      "country": "Colombia",
      "countrycode": "CO",
      "state": "",
      "language": "",
      "votes": 0,
      "codec": "MP3",
      "clickcount": 1,
      "weight": 11
    },
    {
      "stationuuid": "22afa127-172d-4bac-9235-8f6609baae39",
      "name": "Rebel FM - Julia Creek - 99.5 FM (AAC)",
      "url": "https://s8.yesstreaming.net:17099/RblCNQ",
      "url_resolved": "https://s8.yesstreaming.net:17099/RblCNQ",
      "favicon": "https://i.ibb.co/pvxcqNLp/Rebel-995-Rocks-Julia-Creek.webp",
      "tags": "rock",
      "country": "Australia",
      "countrycode": "AU",
      "state": "Queensland",
      "language": "english",
      "votes": 0,
      "codec": "AAC",
      "clickcount": 1,
      "weight": 11
    },
    {
      "stationuuid": "e6a94ac4-16b7-4783-9b51-f265a8106dc4",
      "name": "Radio Eileen",
      "url": "http://radioeileen.ddns.net:8000/live.ogg",
      "url_resolved": "http://radioeileen.ddns.net:8000/live.ogg",
      "favicon": "http://radioeileen.ddns.net/radioeileen/images/logo-small.gif",
      "tags": "",
      "country": "The Netherlands",
      "countrycode": "NL",
      "state": "",
      "language": "",
      "votes": 0,
      "codec": "OGG",
      "clickcount": 0,
      "weight": 33
    },
    {
      "stationuuid": "90804c40-705f-4556-84ce-637386f60aee",
      "name": "CosmosFM 103.8",
      "url": "https://n03.radiojar.com/duh3nm1v6hhvv?rj-ttl=5&rj-tok=AAABf4h9XYsAPKpcpmHw2884vA",
      "url_resolved": "http://n0a.radiojar.com/duh3nm1v6hhvv?rj-ttl=5&rj-tok=AAABmpqf7K8AC3ABIqsNSeiGBw",
      "favicon": "https://cosmosfm.gr/wp-content/uploads/2022/01/logo.png",
      "tags": "",
      "country": "Greece",
      "countrycode": "GR",
      "state": "",
      "language": "",
      "votes": 0,
      "codec": "MP3",
      "clickcount": 0,
      "weight": 33
    }
  ]
}
```

### 十二、官网表单接口

#### 12.1 官网表单提交

- POST {host}/V1/app/EmailSubmit

##### 12.1.1 请求参数

| 名称         | 位置   | 类型     | 必选 | 说明             |
|------------|------|--------|----|----------------|
| email    | body | string | 是  | test@email.com |


##### 12.1.2 返回示例

```shell
curl --location 'http://192.168.1.228:10860/V1/app/EmailSubmit' \
--header 'Content-Type: application/x-www-form-urlencoded' \
--data-urlencode 'email=test@email.com' 
```

### 十三、小说书籍接口

#### 13.1 获所有分类

- POST {host}/V1/book/Category

##### 13.2.1 请求参数

| 名称         | 位置   | 类型     | 必选 | 说明                              |
|------------|------|--------|----|---------------------------------|


##### 13.2.2 返回示例

```shell
curl --location 'http://192.168.1.228:10860/V1/book/Category' \
--header 'Content-Type: application/x-www-form-urlencoded' 
```

```json
{
  "Code": 0,
  "Data": [
    "Drama",
    "Fiction",
    "Horror",
    "Philosophy",
    "Spirituality",
    "Autobiography",
    "Memoir",
    "Nonfiction",
    "Travel",
    "Mystery",
    "Shorts",
    "Comedy",
    "Adventure",
    "Poetry",
    "Fantasy",
    "Satire",
    "Science Fiction",
    "Children’s",
    "Biography"
  ]
}
```


#### 13.2 获取分类下的书籍

- POST {host}/V1/book/CategoryBooks

##### 13.2.1 请求参数

| 名称         | 位置   | 类型     | 必选 | 说明                              |
|------------|------|--------|----|---------------------------------|
| category    | body | string | 是  | 分类                              |


##### 13.2.2 返回示例

```shell
curl --location 'http://192.168.1.228:10860/V1/book/CategoryBooks' \
--header 'Content-Type: application/x-www-form-urlencoded' \
--data-urlencode 'category=Drama' 
```

```json
{
  "Code": 0,
  "Data": [
    {
      "id": 1275,
      "book_key": "eugene-oneill_the-hairy-ape",
      "title": "The Hairy Ape: A Comedy of Ancient and Modern Life in Eight Scenes",
      "creator": "Eugene O’Neill",
      "publisher": "Standard Ebooks",
      "release_date": "2020-06-12T00:43:35Z",
      "language": "en-US",
      "description": "<p>..</p>",
      "cover": "images/cover.svg",
      "subject": "[\"Drama\"]",
      "word_count": 16739,
      "reading_ease": 87.62,
      "chapter_count": 10
    }
  ]
}
```

#### 13.3 获取随机书籍列表

- POST {host}/V1/book/ShuffledList

##### 13.3.1 请求参数

| 名称         | 位置   | 类型     | 必选 | 说明                              |
|------------|------|--------|----|---------------------------------|


##### 13.3.2 返回示例

```shell
curl --location 'http://192.168.1.228:10860/V1/book/ShuffledList' \
--header 'Content-Type: application/x-www-form-urlencoded' 
```

```json
{
  "Code": 0,
  "Data": [
    {
      "id": 1275,
      "book_key": "eugene-oneill_the-hairy-ape",
      "title": "The Hairy Ape: A Comedy of Ancient and Modern Life in Eight Scenes",
      "creator": "Eugene O’Neill",
      "publisher": "Standard Ebooks",
      "release_date": "2020-06-12T00:43:35Z",
      "language": "en-US",
      "description": "<p>..</p>",
      "cover": "images/cover.svg",
      "subject": "[\"Drama\"]",
      "word_count": 16739,
      "reading_ease": 87.62,
      "chapter_count": 10
    }
  ]
}
```

#### 13.4 获取书籍详情

- POST {host}/V1/book/BookDetail

##### 13.4.1 请求参数

| 名称         | 位置   | 类型     | 必选 | 说明   |
|------------|------|--------|----|------|
| id    | body | string | 是  | 书籍id |


##### 13.4.2 返回示例

```shell
curl --location 'http://192.168.1.228:10860/V1/book/BookDetail' \
--header 'Content-Type: application/x-www-form-urlencoded' 
--data-urlencode 'id=938' 
```

```json
{
    "Code": 0,
    "Data": {
        "book": {
            "id": 938,
            "book_key": "voltairine-de-cleyre_poetry",
            "title": "Poetry",
            "creator": "Voltairine de Cleyre",
            "publisher": "Standard Ebooks",
            "release_date": "2022-04-12T02:48:07Z",
            "language": "en-US",
            "description": "<p>...</p>",
            "cover": "images/cover.svg",
            "subject": "[\"Poetry\"]",
            "word_count": 16846,
            "reading_ease": 85.42,
            "chapter_count": 2
        },
        "chapters": [
            {
                "id": 32389,
                "book_key": "voltairine-de-cleyre_poetry",
                "book_id": 938,
                "title": "Poetry",
                "read_url": "text/poetry.xhtml",
                "reading_order": 1
            },
            {
                "id": 32393,
                "book_key": "voltairine-de-cleyre_poetry",
                "book_id": 938,
                "title": "Endnotes",
                "read_url": "text/endnotes.xhtml",
                "reading_order": 2
            }
        ]
    }
}
```


#### 13.5 搜索书籍

- POST {host}/V1/book/SearchBooks

##### 13.5.1 请求参数

| 名称         | 位置   | 类型     | 必选 | 说明                              |
|------------|------|--------|----|---------------------------------|
| q    | body | string | 是  | 关键词                              |
| limit    | body | string | 否  | 返回条数限制 |

##### 13.5.2 返回示例

```shell
curl --location 'http://192.168.1.228:10860/V1/book/SearchBooks' \
--header 'Content-Type: application/x-www-form-urlencoded' \
--data-urlencode 'q=hilosophy' \
--data-urlencode 'limit=1'
```

```json
{
    "Code": 0,
    "Data": [
        {
            "id": 1317,
            "book_key": "jonathan-dymond_an-inquiry-into-the-accordancy-of-war-with-the-principles-of-christianity",
            "title": "An Inquiry Into the Accordancy of War with the Principles of Christianity: And an Examination of the Philosophical Reasoning by Which It Is Defended, with Observations on Some of the Causes of War and on Some of Its Effects",
            "creator": "Jonathan Dymond",
            "publisher": "Standard Ebooks",
            "release_date": "2022-09-09T16:55:52Z",
            "language": "en-US",
            "description": "<p>....</p>",
            "cover": "images/cover.svg",
            "subject": "[\"Philosophy\", \"Spirituality\"]",
            "word_count": 45326,
            "reading_ease": 53.85,
            "chapter_count": 6
        }
    ]
}
```

#### 13.6 书籍排行榜

- POST {host}/V1/book/Rankings

##### 13.6.1 请求参数

| 名称         | 位置   | 类型     | 必选 | 说明                              |
|------------|------|--------|----|---------------------------------|
| limit    | body | string | 否  | 返回条数限制 |

##### 13.6.2 返回示例

```shell
curl --location 'http://192.168.1.228:10860/V1/book/Rankings' \
--header 'Content-Type: application/x-www-form-urlencoded' \
--data-urlencode 'limit=1'
```

```json
{
    "Code": 0,
    "Data": [
        {
            "id": 1317,
            "book_key": "jonathan-dymond_an-inquiry-into-the-accordancy-of-war-with-the-principles-of-christianity",
            "title": "An Inquiry Into the Accordancy of War with the Principles of Christianity: And an Examination of the Philosophical Reasoning by Which It Is Defended, with Observations on Some of the Causes of War and on Some of Its Effects",
            "creator": "Jonathan Dymond",
            "publisher": "Standard Ebooks",
            "release_date": "2022-09-09T16:55:52Z",
            "language": "en-US",
            "description": "<p>....</p>",
            "cover": "images/cover.svg",
            "subject": "[\"Philosophy\", \"Spirituality\"]",
            "word_count": 45326,
            "reading_ease": 53.85,
            "chapter_count": 6
        }
    ]
}
```
