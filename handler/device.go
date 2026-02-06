package handler

import (
    "bytes"
    "fmt"
    "go.manyji.com/lib/encoding/json"
    "go.manyji.com/lib/region"
    "go.manyji.com/lib/region/ipcache"
    "minus_screen_report/internal/db"
    "minus_screen_report/internal/model"
    "minus_screen_report/pkg/lib/formatStruct"
    "minus_screen_report/pkg/lib/log"
    "net/url"
    "strconv"
)

// 机型与设备分布统计
func DeviceReport(t *ReportApiBaseData) {
    var (
        buffer bytes.Buffer
    )

    //fmt.Println("Hello!")
    item := model.DeviceInfo{}
    data := url.Values{}
    if err := json.Unmarshal([]byte(t.Data), &item); err != nil {
        log.Err(err)
    }
    //解析地区信息
    //if err := json.Unmarshal([]byte(item.UserRegion), &item); err != nil {
    //    log.Err(err)
    //}

    // 出口ip获取位置信息和国家地区代码
    if r, err := ipcache.GetRegion(item.IP); err != nil {
        log.Err(fmt.Sprintf("[%s] %v %v", item.IP, err, ipcache.Redis()))
        if item.CountryCode != "" {
            country, r1, r2, r3 := getCountryInfo(item.CountryCode)
            item.UserCountry = country
            item.CountryRegion = country
            item.R1 = r1
            item.R2 = r2
            item.R3 = r3
        }
        // r = &region.Region{R1: 0, R2: 0, R3: 0, R4: 0, R5: 0}
    } else {
        code, country, province, city := resolveRegion(r)
        item.UserCountry = country
        item.CountryRegion = country
        item.UserProvince = province
        item.UserCity = city
        item.CountryCode = code
        item.R1 = r.R1
        item.R2 = r.R2
        item.R3 = r.R3
        item.R4 = r.R4
        item.R5 = r.R5
    }

    data.Set("dev_id", t.DeviceId)
    data.Set("rep_time", strconv.FormatInt(t.Time, 10))
    data.Set("dev_brand", item.DeviceBrand)
    data.Set("dev_model", item.DeviceModel)
    data.Set("sys_version", item.SysVersion)
    data.Set("android_sys_version", item.AndroidSysVersion)
    data.Set("sdk_version", item.SDKVersion)
    data.Set("dev_screen_size", item.DevScreenSize)
    data.Set("country_code", item.CountryCode)
    data.Set("user_country", item.UserCountry)
    data.Set("user_province", item.UserProvince)
    data.Set("user_city", item.UserCity)
    data.Set("user_area", item.UserArea)
    data.Set("uuid", item.Uuid)
    data.Set("google_adid", item.GoogleAdid)
    data.Set("app_version_code", item.AppVersionCode)
    data.Set("app_version_name", item.AppVersionName)
    data.Set("package_name", item.PackageName)
    data.Set("ch", item.Ch)
    data.Set("zch", item.ZCh)
    data.Set("dev_cpu", item.DeviceCpuInfo)
    data.Set("dev_mem", item.DeviceMemInfo)
    data.Set("sys_lang", item.SysLanguage)
    data.Set("net_type", item.NetworkType)
    data.Set("ip", item.IP)
    data.Set("oaid", item.Oaid)
    data.Set("imei", item.Imei)
    data.Set("imsi", item.Imsi)
    data.Set("last_start_time", strconv.FormatInt(t.Time, 10))
    data.Set("patch_code", item.PatchCode)
    data.Set("r1", strconv.Itoa(int(item.R1)))
    data.Set("r2", strconv.Itoa(int(item.R2)))
    data.Set("r3", strconv.Itoa(int(item.R3)))
    data.Set("r4", strconv.Itoa(int(item.R4)))
    data.Set("r5", strconv.Itoa(int(item.R5)))
    data.Set("country_region", item.CountryRegion)
    //港澳台地区特殊处理
    //switch item.CountryCode {
    //case "TW":
    //    data.Set("country_region", "中国台湾")
    //case "HK":
    //    data.Set("country_region", "中国香港")
    //case "MO":
    //    data.Set("country_region", "中国澳门")
    //default:
    //    data.Set("country_region", item.UserCountry)
    //}
    // 更新项
    if item.CountryCode != "" {
        buffer.WriteString("country_code = VALUES(country_code),")
    }
    if item.UserCountry != "" {
        buffer.WriteString("user_country = VALUES(user_country),")
    }
    buffer.WriteString("user_province = VALUES(user_province),")
    buffer.WriteString("country_region = VALUES(country_region),")
    buffer.WriteString("user_area = VALUES(user_area),")
    buffer.WriteString("user_city = VALUES(user_city),")
    buffer.WriteString("rep_time = VALUES(rep_time),")
    buffer.WriteString("sys_version = VALUES(sys_version),")
    buffer.WriteString("sys_lang = VALUES(sys_lang),")
    buffer.WriteString("android_sys_version = VALUES(android_sys_version),")
    buffer.WriteString("app_version_code = VALUES(app_version_code),")
    buffer.WriteString("app_version_name = VALUES(app_version_name),")
    buffer.WriteString("package_name = VALUES(package_name),")
    buffer.WriteString("ch = VALUES(ch),")
    buffer.WriteString("patch_code = VALUES(patch_code),")
    buffer.WriteString("ip = VALUES(ip),")
    buffer.WriteString("r1 = VALUES(r1),")
    buffer.WriteString("r2 = VALUES(r2),")
    buffer.WriteString("r3 = VALUES(r3),")
    buffer.WriteString("r4 = VALUES(r4),")
    buffer.WriteString("r5 = VALUES(r5)")
    updateOption := buffer.String()

    parseData := formatStruct.ParseStructFields(&model.DeviceInfo{}, "id")
    sql, values := parseData.FormatAddSql("report_devices", data)
    sql = sql + "  ON DUPLICATE KEY UPDATE " + updateOption

    //println(sql)
    if _, err := db.DB().Exec(sql, values...); err != nil {
        log.Err(err)
    }
    //fmt.Println(data)
}

func resolveRegion(r *region.Region) (string, string, string, string) {
    var (
        countryCode  string
        countryName  string
        provinceName string
        cityName     string
    )

    querySQL := "SELECT sc.code,sc.name AS country_name,sp.cnName AS province_name,ct.`name` AS city_name FROM sys_city ct " +
        "LEFT JOIN sys_province sp ON ct.r1=sp.r1 AND ct.r2=sp.r2 AND ct.r3=sp.r3 AND ct.r4=sp.r4 " +
        "LEFT JOIN sys_country sc ON sc.`code`= sp.`code` WHERE sp.r1=? AND sp.r2=? AND sp.r3=? AND sp.r4=? AND ct.cityId=?"
    err := db.DB().QueryRow(querySQL, r.R1, r.R2, r.R3, r.R4, r.R5).Scan(&countryCode, &countryName, &provinceName, &cityName)
    if err != nil {
        log.Err(err)
        queryCountrySQL := "SELECT sc.code,sc.name AS country_name FROM sys_country sc WHERE sc.r1=? AND sc.r2=? AND sc.r3=?"
        _ = db.DB().QueryRow(queryCountrySQL, r.R1, r.R2, r.R3).Scan(&countryCode, &countryName)
    }
    return countryCode, countryName, provinceName, cityName
}

func getCountryInfo(code string) (string, uint8, uint8, uint8) {
    var (
        countryName string
        r1          uint8
        r2          uint8
        r3          uint8
    )
    querySQL := "SELECT name,r1,r2,r3 FROM sys_country WHERE code=?"
    err := db.DB().QueryRow(querySQL, code).Scan(&countryName, &r1, &r2, &r3)
    if err != nil {
        log.Err(err)
        return "", 0, 0, 0
    }
    return countryName, r1, r2, r3
}
