# 星座运势接口文档模板

## 概述

- 接口域名：`http://192.168.1.126:17087`
- 请求格式：`application/json`
- 返回格式：`application/json`

---

## 通用返回格式

```json
{
  "code": 0,
  "message": "ok",
  "data": {}
}
```

字段说明：

| 字段名     | 类型     | 说明         |
|---------|--------|------------|
| code    | int    | 状态码，0 表示成功 |
| message | string | 提示信息       |
| data    | object | 返回数据体      |

---

## 接口列表

### 1. 星座运势 public

- **接口地址**：`POST/GET /api/v1/horoscope`
- **功能描述**：获取星座运势

#### 请求参数

| 参数名  | 类型     | 是否必填 | 说明                                                                                                                                                                                  |
|------|--------|------|-------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------|
| flag | string | 是    | 格式为<br/>指定日期： 2025-06-03<br/>指定月份：2025-06<br/>2025年第25个星期：2025-w25                                                                                                                  |
| sign | string | 否    | ARIES/白羊<br />TAURUS/金牛<br />GEMINI/双子<br />CANCER/巨蟹<br />LEO/狮子<br />VIRGO/处女<br />LIBRA/天秤<br />SCORPIO/天蝎<br />SAGITTARIUS/射手<br />CAPRICORN/摩羯<br />AQUARIUS/水瓶<br />PISCES/双鱼 |

#### 请求示例

```json
{
  "flag": "2025-06-03",
  "sign": "GEMINI"
}
```

#### 返回示例

```json
{
  "code": 0,
  "message": "ok",
  "data": [
    {
      "id": 444,
      "date": "2025-06-03",
      "date_unit": "day",
      "sign": "GEMINI",
      "sign_zh": "双子",
      "fortune": {
        "en": "Today, Gemini will find themselves at a crossroads, with opportunities for growth and change. Stay adaptable and open-minded as you navigate through the day's challenges.",
        "zh": "今天，双子座将面临一个十字路口，有机遇成长和改变。保持适应力和开放的心态，应对今天的挑战。",
        "zht": "今天，雙子座將面臨一個十字路口，有機會成長和改變。保持適應力和開放心態，應對今天的挑戰。"
      },
      "fortune_love": {
        "en": "Romantic connections may be heightened today, so take the initiative to express your feelings. Be honest and direct with your partner.",
        "zh": "今天的浪漫联系可能会增强，所以要主动表达你的感情。对你的伴侣要诚实和直接。",
        "zht": "今天的浪漫聯繫可能會增強，所以要主動表達你的感情。對你的伴侶要誠實和直接。"
      },
      "fortune_business": {
        "en": "Business endeavors may require extra focus and creativity today. Collaborate with others to find innovative solutions.",
        "zh": "今天的商业努力可能需要额外的专注和创造力。与他人合作，找到创新的解决方案。",
        "zht": "今天的商業努力可能需要額外的專注和創造力。與他人合作，找到創新的解決方案。"
      },
      "fortune_wealth": {
        "en": "Financial decisions should be made with caution today. Review your budget and avoid impulsive spending.",
        "zh": "今天的财务决策应谨慎行事。审查你的预算，避免冲动消费。",
        "zht": "今天的財務決策應謹慎行事。審查你的預算，避免衝動消費。"
      },
      "fortune_health": {
        "en": "Take care of your physical and mental well-being today. Engage in light exercise and practice mindfulness.",
        "zh": "今天要照顾好你的身体和心理健康。进行轻度锻炼并练习正念。",
        "zht": "今天要照顧好你的身體和心理健康。進行輕度鍛煉並練習正念。"
      },
      "lucky_items": {
        "en": "Carry a blue stone or wear blue clothing to attract positive energy.",
        "zh": "携带蓝色石头或穿蓝色衣服以吸引正能量。",
        "zht": "攜帶藍色石頭或穿藍色衣服以吸引正能量。"
      },
      "lucky_color": {
        "en": "Blue",
        "zh": "蓝色",
        "zht": "藍色"
      },
      "point": {
        "en": "Stay flexible and maintain a positive outlook. Your adaptability will serve you well today.",
        "zh": "保持灵活并保持积极的态度。你的适应力今天会对你有很大帮助。",
        "zht": "保持靈活並保持積極的態度。你的適應力今天會對你有很大幫助。"
      },
      "score": 4,
      "score_love": 3,
      "score_business": 4,
      "score_wealth": 3,
      "score_health": 5,
      "lucky_number": 7,
      "lucky_time": "09:00-11:00",
      "updated_at": "2025-06-03T17:19:40+08:00",
      "created_at": "2025-06-03T17:19:40+08:00"
    }
  ]
}
```

#### Data：
| data             | 类型                        | 说明             |
|------------------|---------------------------|----------------|
| date             | string                    | 格式化的日期         |
| date_unit        | string                    | day/week/month |
| sign             | string                    | 星座             |
| sign_zh          | string                    | 星座中文           |
| fortune          | [LangObject](#LangObject) | 综合运势           |
| fortune_love     | [LangObject](#LangObject) | 爱情运势           |
| fortune_business | [LangObject](#LangObject) | 事业运势           |
| fortune_wealth   | [LangObject](#LangObject) | 财富运势           |
| fortune_health   | [LangObject](#LangObject) | 健康运势           |
| lucky_items      | [LangObject](#LangObject) | 幸运物品           |
| lucky_color      | [LangObject](#LangObject) | 幸运颜色           |
| point            | [LangObject](#LangObject) | 建议             |
| score            | int                       | 综合指数           |
| score_love       | int                       | 爱情指数           |
| score_business   | int                       | 事业指数           |
| score_wealth     | int                       | 财富指数           |
| score_health     | int                       | 健康指数           |
| lucky_number     | int                       | 幸运数字           |
| lucky_time       | string                    | 幸运时间           |

#### LangObject：
| LangObject | 类型     | 说明   |
|------------|--------|------|
| en         | string | 英文   |
| zh         | string | 简体中文 |
| zht        | string | 繁体中文 |

## 错误码列表

| code | message | 描述   |
|------|---------|------|
| 0    | 成功      | 一切正常 |
