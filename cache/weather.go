package cache

import (
    "crypto/ed25519"
    "crypto/x509"
    "encoding/pem"
    "fmt"
    "github.com/golang-jwt/jwt/v5"
    "go.manyji.com/lib/log"
    "minus_screen_api/internal/db"
    "minus_screen_api/internal/model"
    libcom "minus_screen_api/internal/server/com"
    "time"
)

var (
    WeatherTokenCachePrefix = "weatherToken"
    WeatherDataCachePrefix  = "weatherData"
    HotCityListCachePrefix  = "hotCityListCache" // 热门城市缓存
    AirQualityCachePrefix   = "airQualityCache"  // 空气质量缓存
    HFApi                   = map[string]string{
        "apiUrl":    "https://mb487qrcgc.re.qweatherapi.com",
        "projectId": "4D2EBCBFRC",
        "keyId":     "K65EAB3CCM",
        "privateKey": `-----BEGIN PRIVATE KEY-----
MC4CAQAwBQYDK2VwBCIEIJIopUYkAmWSS+faG6uINdI5do8NS3/Q+QXJjnS76+Y1
-----END PRIVATE KEY-----`,
    }
)

// 获取jwttoken
func GetWeatherTokenCache() (string, error) {
    cacheToken, err := db.SysRedis().String(WeatherTokenCachePrefix).Get().String()
    if cacheToken != "" {
        return cacheToken, err
    }
    // 解析PEM格式的私钥
    block, _ := pem.Decode([]byte(HFApi["privateKey"]))
    if block == nil {
        log.Err("GetWeatherTokenCache 无法解析PEM格式的私钥")
        return "", err
    }

    privateKey, err := x509.ParsePKCS8PrivateKey(block.Bytes)
    if err != nil {
        log.Err("GetWeatherTokenCache 解析私钥失败: ", err)
        return "", err
    }

    ed25519PrivateKey, ok := privateKey.(ed25519.PrivateKey)
    if !ok {
        log.Err("GetWeatherTokenCache 私钥不是Ed25519格式")
        return "", err
    }

    // 创建JWT声明
    claims := jwt.MapClaims{
        "iat": jwt.NewNumericDate(time.Now().Add(-30 * time.Second)), // 30秒前
        "exp": jwt.NewNumericDate(time.Now().Add(2 * time.Hour)),     // 15分钟后
        "sub": HFApi["projectId"],
    }

    // 创建token
    token := jwt.NewWithClaims(jwt.SigningMethodEdDSA, claims)
    token.Header["kid"] = HFApi["keyId"]

    // 签名并获取完整的编码后的token
    tokenString, err := token.SignedString(ed25519PrivateKey)
    if err != nil {
        log.Err("GetWeatherTokenCache 签名失败: ", err)
        return "", err
    }
    err = db.SysRedis().String(WeatherTokenCachePrefix).Set(tokenString).Error()
    db.SysRedis().Key(WeatherTokenCachePrefix).Expire(5400).Error()
    if err != nil {
        log.Err(fmt.Sprintf("GetWeatherTokenCache 获取token缓存数据失败 %v", err))
    }
    return tokenString, nil
}

// 获取天气数据缓存
func GetWeatherDataCache(url string) (string, error) {
    return db.SysRedis().String(fmt.Sprintf("%s:%s", WeatherDataCachePrefix, url)).Get().String()
}

// 保存天气数据缓存
func SaveWeatherDataCache(url string, cacheData string, exp int) error {
    k := fmt.Sprintf("%s:%s", WeatherDataCachePrefix, url)
    err := db.SysRedis().String(k).Set(cacheData).Error()
    _ = db.SysRedis().Key(k).Expire(exp).Error()
    return err
}

// 保存每日天气预报缓存
func SaveWeatherDayCache(url string, cacheData string) error {
    loc := time.Now().Location()
    // 计算明天凌晨的时间
    year, month, day := time.Now().Date()
    midnight := time.Date(
        year, month, day, 0, 0, 0, 0, loc,
    ).AddDate(0, 0, 1)
    timestamp := midnight.Unix()
    k := fmt.Sprintf("%s:%s", WeatherDataCachePrefix, url)
    err := db.SysRedis().String(k).Set(cacheData).Error()
    _ = db.SysRedis().Key(k).ExpireAt(int(timestamp)).Error()
    return err
}

// 获取热门城市列表缓存
func GetHotCityListCache(key string) *model.HotCityData {
    var data *model.HotCityData
    k := HotCityListCachePrefix
    isset, _ := db.SysRedis().Hash(k).HExists(key).Bool()
    if isset {
        cacheData, _ := db.SysRedis().Hash(k).HGet(key).String()
        err := libcom.JsonDecode(cacheData, &data)
        if err != nil {
            log.Err(fmt.Sprintf("%v ", err))
        }
    }
    return data
}

// 写入热门城市列表缓存
func SetHotCityListCache(key string, data *model.HotCityData) {
    k := HotCityListCachePrefix
    _Json, err := libcom.JsonEncode(data)
    lock := db.SysRedis().Lock("hotCityCache").Lock(10)
    defer lock.Unlock()
    err = db.SysRedis().Hash(k).HSet(key, _Json).Error()
    _ = db.SysRedis().Key(k).Expire(1800).Error()

    if err != nil {
        log.Err(fmt.Sprintf("SetHotCityListCache 缓存数据失败 %v", err))
    }
}

// GetAirQualityCache 获取实时空气质量缓存
func GetAirQualityCache(key string) *model.AirQualityData {
    var data *model.AirQualityData
    k := AirQualityCachePrefix
    isset, _ := db.SysRedis().Hash(k).HExists(key).Bool()
    if isset {
        cacheData, _ := db.SysRedis().Hash(k).HGet(key).String()
        err := libcom.JsonDecode(cacheData, &data)
        if err != nil {
            log.Err(fmt.Sprintf("%v ", err))
        }
    }
    return data
}

// SetAirQualityCache 写入实时空气质量缓存
func SetAirQualityCache(key string, data *model.AirQualityData) {
    k := AirQualityCachePrefix
    _Json, err := libcom.JsonEncode(data)
    lock := db.SysRedis().Lock("airQuality").Lock(10)
    defer lock.Unlock()
    err = db.SysRedis().Hash(k).HSet(key, _Json).Error()
    _ = db.SysRedis().Key(k).Expire(1800).Error()

    if err != nil {
        log.Err(fmt.Sprintf("SetAirQualityCache 缓存数据失败 %v", err))
    }
}
