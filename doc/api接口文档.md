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





2.股票资源相关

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
  "Data": [
    {
      "indicators": [
        {
          "timestamp": 1748333282,
          "low": 507,
          "volume": 14998877,
          "high": 514.5,
          "open": 508.5,
          "close": 512,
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
        "regular_market_day_high": 514.5,
        "regular_market_day_low": 507,
        "regular_market_volume": 14998877,
        "long_name": "TENCENT",
        "short_name": "TENCENT"
      }
    },
    {
      "indicators": [
        {
          "timestamp": 1748007000,
          "low": 64.97000122070312,
          "volume": 1432200,
          "high": 65.9000015258789,
          "open": 64.97000122070312,
          "close": 65.76000213623047,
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





### 3.资讯相关

#### 3.1 精选资讯

- POST {host}/GetChoiceNews

##### 3.1.1 请求参数

| 名称 | 位置 | 类型 | 必选           | 说明 |
| ---- | ---- | ---- | -------------- | ---- |
| num  | body | int  | 否 （默认5条） | 数量 |

##### 3.1.2 返回示例

- 描述内容过长时,注意隐藏

```json
{
    "Code": 0,
    "Data": {
        "list": [
            {
                "id": 45,
                "cover": "https://ichef.bbci.co.uk/news/240/cpsprodpb/9029/live/d8f63040-2f99-11f0-9040-1d6a74e162d6.jpg.webp",
                "title": "Nissan to cut 11,000 more jobs and shut seven factories",
                "description": "Getty ImagesNissan has said it will cut another 11,000 jobs globally as it shakes up the business in the face of weak sales in its key markets of the US and China.It brings the total number of layoffs announced by Japan's third-biggest car maker in the last year to about 20,000, or 15% of its workforce.It was not immediately clear where the job cuts will be made, but the carmaker said it would reduce the number of its plants from 17 to 10 by 2027.Nissan currently employs about 133,500 people globally, with about 6,000 workers at its manufacturing operations in Sunderland.The layoffs come on top of 9,000 job cuts Nissan announced in November as part of a cost saving effort that it said would reduce its global production by a fifth.In February, talks between Nissan and its larger rival Honda collapsed after the firms failed to agree on a multi-billion-dollar tie-up.The merger would have created a $60bn (£46bn) motor industry giant, the fourth largest in the world by vehicle sales after Toyota, Volkswagen and Hyundai.After the failure of the negotiations, then-chief executive Makoto Uchida was replaced by Ivan Espinosa, the company's chief planning officer and head of its motorsports division.",
                "content": "",
                "link": "https://www.bbc.com/news/articles/clyg250pe81o",
                "views": 0
            },
            {
                "id": 2,
                "cover": "",
                "title": "Telegram 封禁被指洗钱高达 84 亿美元的新币担保",
                "description": "加密货币追踪公司 Elliptic 发表研究报告，称自 2022 年以来，名叫“新币担保（Xinbi Guarantee）” 的公司通过基于 Telegram 的市场促成了至少 84 亿美元的交易。Telegram 在收到举报之后封禁了新币担保相关的频道和用户账号。新币担保自称是加密支付中介，报告称过去几年新币担保在 Telegram 上发展成为一个功能齐全的地下集市，提供了提现、洗钱、数据窃取、针对性雇佣骚扰，代孕和卵子捐赠，甚至还有疑似青少年性交易服务。它的公司注册地点是美国的科罗拉多州。调查发现，印度加密货币交易所 WazirX 去年 7 月被盗的价值数亿美元的加密货币有少数就是通过新币担保洗白的。Telegram 今年 2 月封禁了与新币担保类似服务的汇旺集团旗下的 Huione 担保，但 Huione 很快又重新创建它的频道。Huione 担保涉及的洗钱金额高达 240 亿美元。美国财政部的  Financial Crimes Enforcement Network 已将汇旺集团列入参与已知洗钱活动的黑名单，限制其使用美国金融机构的服务。",
                "content": "",
                "link": "https://www.solidot.org/story?sid=81283",
                "views": 6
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

##### 3.2.2 返回示例

- 描述内容过长时,注意隐藏

```json
{
    "Code": 0,
    "Data": {
        "list": [
            {
                "id": 21,
                "cover": "https://image.gcores.com/f8f1764f09a8e042a1659af86a11119a-920-496.png?x-oss-process=image/resize,limit_1,m_fill,w_626,h_292/quality,q_90",
                "title": "《王国之心》系列游戏《王国之心Missing-Link》宣布终止开发",
                "description": "5月14日，Square Enix宣布将取消正在开发中的《王国之心》系列游戏《王国之心 Missing-Link》的开发。停止开发的理由是“虽然我们一直在进行开发和调整，以便让更多人能够享受游戏的乐趣，但我们认为长期提供让所有人满意的服务会很困难，所以决定终止开发，非常抱歉。”但公告中表示《王国之心4》正在制作中，还请各位玩家期待新作。",
                "content": "",
                "link": "https://www.gcores.com/articles/198705",
                "views": 0
            },
            {
                "id": 22,
                "cover": "https://image.gcores.com/6efc09bdf8f9a3df15aa9af1512a0295-900-383.jpg?x-oss-process=image/resize,limit_1,m_fill,w_626,h_292/quality,q_90",
                "title": "HLA播客上新丨魔法教程VOL6：怎样和你爱的人一起玩游戏?",
                "description": "探索游戏素养教育的深度之旅：\"游戏魔法三术\"系列收官之作即将上线。本期刘梦霏馆长与白广大老师深入探讨\"共创术\"，完整呈现从理解玩家到设计体验再到共同创造的教育方法论。他们分析中国游戏素养现状，剖析创作门槛，分享如何通过共同体验打破文化鸿沟。一场关于如何让每个人重新成为\"游戏的人\"的思想盛宴。2025年5月10日，机核主编白广大老师再次来到游戏的人档案馆，与刘梦霏馆长进行了一场关于游戏素养与教育的深度对谈。在这场《游戏育人魔法教程》的第6集录制中，两位游戏之道修行者不仅解析了中国游戏素养的现状困境，更探讨了如何将游戏从文化边缘带入教育与社会的核心议题。 \n第六集已经上线，以下为播客部分摘要，欢迎关注机核会员节目《游戏育人魔法教程》查看全集。 \n游戏魔法三术：从理解到创造的完整方法论《游戏育人魔法教程》系列播客自开播以来，逐步揭开了游戏魔法三术的核心方法论，它们构成了一套完整的游戏素养教育体系。从\"识人术\"理解玩家类型与心理需求，到\"造境术\"探索游戏化设计的\"天地人\"框架，再到本期的\"共创术\"——这三术如同三位一体的魔法连招，为我们提供了一套从认知到行动的完整路径。\n识人术识人术（HLA玩家分类）是理解游戏与人之间关系的入口。它帮助我们识别不同玩家类型——探索者、社交家、创造者、思想者——以及他们的心理需求与行为模式。只有理解了玩家的多样性，我们才能设计出真正包容多元体验的游戏与教育方案。\n造境术造境术（游戏化设计方法论\"天地人\"）则是将游戏元素巧妙融入现实环境的艺术。造境术的核心是魔法，以魔杖（道具）、魔法场（通过仪式打开的场域）以及魔法（动作&amp;循环）的为比喻主要切入点，通过天（精神、价值观）、地（魔圈）、人（四类玩家）创造一个平衡的游戏化系统，这种结构性思维使游戏化设计不再是简单地加入积分与徽章，而是创造真正有意义的体验。\n共创术本期播客的核心为共创术，作为三术的收官，将焦点从设计者转向每一个“游戏的人”，强调的是如何通过人类学的方法,拓展游戏作用的魔圈,通过切实的方法论让每一个游戏的人都能成为共创的一部分。这三术并非割裂的技能，而是互相支撑的整体，如同一个由理解、设计与创造构成的生态系统，共同构筑了游戏素养教育的完整图景。游戏素养与社会现状：文化鸿沟的挑战 中国的低游戏素养困境 中国仍然是一个普遍低游戏素养的社会。许多人对游戏的理解停留在表层，将其简单定义为\"小孩玩的玩意儿\"，这种刻板印象导致游戏素养教育面临重重阻碍。游戏素养不同于简单的科普活动，它属于深层次的教育范畴，需要从基础认知开始，循序渐进地提升。这种认知鸿沟不仅体现在普通大众中，也存在于教育系统和监管层面。游戏被误解为单纯的娱乐消遣，甚至被污名化为青少年成长的负面因素。然而，游戏与教育的关系远比大众认知更为深刻，档案馆正在推行的游戏素养（Game Literacy）正是打破传统偏见，推动游戏正向价值释放的重要理念。 游戏作为综合艺术的传达困境 游戏是一种最强大的综合艺术形式，像《最终幻想7重制版》这样的作品，其技术、艺术、音乐、美术等元素融合得如此完美，能够深深打动玩家。但向非玩家解释这一点却异常困难，因为游戏必须亲身体验才能真正理解。 \n 这种体验的独特性构成了游戏素养传播的核心挑战——如何让没有游戏体验的人理解游戏的深度？在推动游戏素养教育时，我们需要认识到游戏素养是一套批判性认识与利用游戏的体系：对游戏者而言，意味着他们能够理解、反思、创造并自控游戏，成为负责任的玩家；对社会各界而言，意味着能够理性认识、理解并为积极目的利用游戏。  家长观念的转变契机尽管挑战重重，但两位老师都观察到了积极变化的趋势。时代发展正在逐渐改变家长的观念，中国家长群体的认知正在悄然转变。两位老师一致认为，要促进这种转变，关键在于创造共同体验——先让家长和孩子一起玩游戏，让家长意识到自己也是\"游戏的人\"，通过共同的游戏经历唤醒他们对游戏的正确认知。正如刘梦霏老师在工作坊实践中所发现的，当家长亲身体验游戏后，他们中许多人终于能够理解为何孩子对游戏如此痴迷，并从中找到与孩子建立更深层交流的契机。近期刘梦霏老师再次作客\"幸福家·家庭教育服务园地\"，也针对家长们关于游戏素养与亲子关系的困惑进行了深入解答。\n如需观看回放，请点击链接游戏化设计与体验型游戏的力量  游戏化设计的核心原则 作为\"造境术\"的延续，两位老师深入探讨了游戏化设计的本质。真正有效的游戏化设计不是简单地添加徽章与积分系统，而是将游戏元素巧妙融入现实环境，提升体验与参与度。在档案馆带领的教师游戏化工作坊中，刘梦霏老师强调游戏化教学设计应当具备包容性和易用性，避免过于复杂的操作与规则。真正有效的游戏化设计不是让现实\"变成游戏\"，而是让现实中的活动能够唤起人们内在的游戏精神——探索、挑战、创造与反思。  体验型游戏的特殊魅力 在讨论中，老师们还提到，体验型游戏如《风之旅人》这样的作品，操作简单易懂，没有明确的输赢标准，却能够激发玩家深刻的情感共鸣和哲学思考。这类游戏特别适合游戏素养较低的人群，能够帮助他们绕过技术门槛直接感受游戏的艺术魅力，进入反思状态。 \n体验型游戏往往通过情感连接而非技能挑战来吸引玩家，它们展现了游戏媒介超越纯粹娱乐功能的可能性，成为情感表达、文化传承和社会反思的重要载体。这种认知转变对游戏素养教育至关重要——游戏不再被视为简单的消遣，而是被认识为一种有深度、有表达力的文化形式。 游戏的包容性与多样性  反映多元生活的游戏世界 作为\"共创术\"的核心维度，两位专家强调了游戏应当能够反映不同人群的生活文化，避免刻板印象和单一视角。刘梦霏老师分享了档案馆\"游戏×社会\"的社会实践案例，如通过游戏展现中国沙漠治理的实践，让玩家了解真实的沙漠环境和治沙人的工作。这样的游戏超越了纯粹娱乐的功能，成为社会关怀的工具，表达对不同群体的关注与理解。 \n游戏的包容性不仅仅体现在内容上，还应该反映在设计思路中，游戏背后都应该有创作者独特的生活经验和价值观，这种多样性是游戏媒介最珍贵的特质之一。  打破身体限制的游戏设计 游戏设计应当考虑不同玩家的需求，如体感游戏、外设辅助游戏等，让各个年龄段、不同身体状况的玩家都能享受游戏带来的乐趣。例如，Wii Fit 的跑步游戏让玩家在现实空间中用身体玩游戏，为身体活动打开了全新可能。 \n 档案馆在2024年4月举办的\"游戏的众：游戏×残障\"主题月活动，进一步展示了包容性游戏设计的重要性。通过沉浸式体验和专家研讨，活动深入探讨了残障友好游戏的设计原则，为开发者提供实践参考。  游戏创作的门槛与方法  打破创作神话 \"共创术\"的核心理念之一，就是打破游戏创作被神秘化的现象。刘梦霏老师分享了档案馆在未来教师教案游戏化工作坊中的实践，当提供适当的引导和工具时，即使是没有编程背景的教师也能设计出富有创意的游戏化教案。两次教师教案工作坊中，来自不同学科的教师团队成功设计了近40份创新游戏化教案，涵盖基础学科、职业教育、生命教育等多个领域。 \n 激发创造力的简单工具 简单而有效的工具和游戏化框架能够激发创造力，如故事骰子、填空纸等。对于孩子来说，创造游戏本身就是一种游戏，在玩中创造是最自然的学习方式。在《游戏星球》纪录片中的实践：让沙漠地区的孩子从\"五感\"切入，结合自身对沙漠的理解设计游戏，不仅培养了他们的创造力，也强化了对本地环境的认知与连接。 \n 游戏的灵光（Aura）与创作者状态  超越机制的游戏灵光  游戏的吸引力不仅在于精密的机制设计，更在于创作者的个人状态和情感投入，这种难以言传的特质可以称为游戏的\"灵光\"。它能够反映创作者独特的视角和情感表达，使游戏具有感染力。很多时候，玩家被打动的不是游戏的技术复杂度，而是感受到创作者通过游戏传递的真诚情感。  保持\"游戏的人\"的创作状态 创作者应当保持\"游戏的人\"(Homo Ludens)的状态，保持好奇心和创造力，在商业考量与艺术表达间寻找平衡。行业中我们有时会看到一些技术精湛的作品，虽然制作精良，但可能在某种程度上缺少一些能引发共鸣的特质，这或许与创作过程中的环境和创作者的状态有关，当游戏制作仅被视为一项任务时，可能会在无意中影响到作品的灵魂。相较而言，那些由充满热情的开发者倾注心血的作品，即便在技术呈现上略显简朴，却往往能传递出一种特殊的感染力与活力。这种我们可以称之为\"灵光\"的品质，往往来源于创作者的真实体验与情感投入，成为作品中最为珍贵的人文底蕴，这是单纯的技术很难复制的价值所在。 游戏素养教育的方法论总结  破除\"我执\"，创造共同体验 在游戏素养教育中，\"游\"的状态比\"戏\"的知识更为重要。传播者需要放下玩家的优越感，关注游戏体验而非知识传达，根据不同对象的喜好选择合适的游戏风格。在档案馆的实践中，我们发现最有效的方式不是讲述游戏的历史和理论，而是创造共同参与的游戏体验，让人们在游戏中自然地发现其价值。  注重\"游\"的氛围营造 为家人朋友创造轻松愉快的游戏氛围至关重要。体感游戏如《Just Dance》往往是良好的入口，让人们自然而然地进入探索、创造、社交和思考的状态。当我们不把游戏当作严肃的技术活动，而是将其视为一种自然而然的玩耍状态时，人们更容易接受并投入其中，这恰恰是游戏素养教育的关键。  鼓励基于现有游戏的创作 鼓励玩家基于现有游戏或道具进行创作与改编，是培养游戏创造力的有效途径。鼓励参与者对利用已有的游戏引擎和素材进行修改或扩展，这种'站在巨人肩膀上'的方法降低了创作门槛，同时保留了创造的乐趣。  游戏素养教育的未来展望 我们相信，游戏素养教育正从边缘走向教育与文化的核心议题。2024年，游戏的人档案馆不仅在北京四中、爱哲安民未来学校、首都师范大学等多所教育机构开展了游戏素养教育活动，还通过\"游戏载道\"系列讲座与北京首都图书馆合作，将游戏文化研究引入传统文博机构。目前第六期已经上线，我们很高兴在评论区看多更多“游戏的人”因节目而产生改变。在游戏的世界里找寻那些被忽视的可能性，共同探索\"游戏的人\"所蕴含的无限潜能。\n\n\n\n\n关注我们的机核会员播客《游戏育人魔法教程》，一起探索游戏素养教育的无限可能。",
                "content": "",
                "link": "https://www.gcores.com/articles/198673",
                "views": 0
            }
        ],
        "total": 55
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
            "id": 1,
            "cover": "",
            "title": "微软裁员 3%",
            "description": "微软在公布超出预期的季度财报的同时宣布裁员 3%，所有级别、团队和地区的员工都受到影响。截至去年 6 月底，微软在全球有 22.8 万名员工，3% 意味着会有 6-7 千名员工被裁。这是微软自 2023 年裁员一万人以来规模最大的一轮裁员。今年 1 月微软根据绩效裁掉了少数员工。微软发言人称，最新裁员与绩效无关。",
            "content": "微软在公布超出预期的季度财报的同时宣布裁员 3%，所有级别、团队和地区的员工都受到影响。截至去年 6 月底，微软在全球有 22.8 万名员工，3% 意味着会有 6-7 千名员工被裁。这是微软自 2023 年裁员一万人以来规模最大的一轮裁员。今年 1 月微软根据绩效裁掉了少数员工。微软发言人称，最新裁员与绩效无关。\n<p></p>",
            "link": "https://www.solidot.org/story?sid=81284",
            "views": 0
        }
    }
}
```





### 4. 天气相关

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
            "obsTime": "2025-05-23T15:24+08:00",
            "temp": "22",
            "feelsLike": "21",
            "icon": "104",
            "text": "阴",
            "wind360": "0",
            "windDir": "北风",
            "windScale": "2",
            "windSpeed": "7",
            "humidity": "38",
            "precip": "0.0",
            "pressure": "1011",
            "vis": "24",
            "cloud": "91",
            "dew": "9"
        }
    }
}
```



#### 4.3 获取**每日天气预报**

- POST {host}/GetDayWeather

##### 4.3.1 请求参数

| 名称     | 位置 | 类型   | 必选           | 说明                                                         |
| -------- | ---- | ------ | -------------- | ------------------------------------------------------------ |
| location | body | string | 是             | `location`**(必选)**需要查询地区的[LocationID](https://dev.qweather.com/docs/resource/glossary/#locationid)例如 `location=101010100` |
| lang     | body | string | 否 （默认 zh） | 多语言设置，请阅读[多语言](https://dev.qweather.com/docs/resource/language/)文档，了解我们的多语言是如何工作、如何设置以及数据是否支持多语言 |
| unit     | body | string | 否（默认 m）   | 数据单位设置，可选值包括`unit=m`（公制单位，默认）和`unit=i`（英制单位）。更多选项和说明参考[度量衡单位](https://dev.qweather.com/docs/resource/unit)。 |
| day      | body | int    | 否（默认3）    | 预报天数，支持最多30天预报，可选值：3,7,10,15,30             |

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
            },
            {
                "fxDate": "2025-05-24",
                "sunrise": "04:53",
                "sunset": "19:31",
                "moonrise": "02:41",
                "moonset": "16:26",
                "moonPhase": "残月",
                "moonPhaseIcon": "807",
                "tempMax": "28",
                "tempMin": "15",
                "iconDay": "100",
                "textDay": "晴",
                "iconNight": "150",
                "textNight": "晴",
                "wind360Day": "225",
                "windDirDay": "西南风",
                "windScaleDay": "1-3",
                "windSpeedDay": "3",
                "wind360Night": "225",
                "windDirNight": "西南风",
                "windScaleNight": "1-3",
                "windSpeedNight": "3",
                "humidity": "24",
                "precip": "0.0",
                "pressure": "1005",
                "vis": "25",
                "cloud": "0",
                "uvIndex": "10"
            },
            {
                "fxDate": "2025-05-25",
                "sunrise": "04:53",
                "sunset": "19:32",
                "moonrise": "03:08",
                "moonset": "17:44",
                "moonPhase": "残月",
                "moonPhaseIcon": "807",
                "tempMax": "28",
                "tempMin": "17",
                "iconDay": "100",
                "textDay": "晴",
                "iconNight": "150",
                "textNight": "晴",
                "wind360Day": "225",
                "windDirDay": "西南风",
                "windScaleDay": "1-3",
                "windSpeedDay": "3",
                "wind360Night": "45",
                "windDirNight": "东北风",
                "windScaleNight": "1-3",
                "windSpeedNight": "3",
                "humidity": "44",
                "precip": "0.0",
                "pressure": "1008",
                "vis": "24",
                "cloud": "1",
                "uvIndex": "10"
            }
        ]
    }
}
```





