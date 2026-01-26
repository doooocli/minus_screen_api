package handler

import (
    "bytes"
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
    if err := json.Unmarshal([]byte(item.UserRegion), &item); err != nil {
        log.Err(err)
    }

    // 如果客户端上报地址为空，根据客户出口ip查找位置信息
    if item.UserCountry == "" {
        r, err := ipcache.GetRegion(item.IP)
        if err != nil {
            log.Err(err, ipcache.Redis())
            r = &region.Region{R1: 0, R2: 0, R3: 0, R4: 0, R5: 0}
        }
        item.UserCountry, item.UserProvince = resolveRegion(r)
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

    //港澳台地区特殊处理
    switch item.CountryCode {
    case "TW":
        data.Set("country_region", "台湾省")
    case "HK":
        data.Set("country_region", "香港特别行政区")
    case "MO":
        data.Set("country_region", "澳门特别行政区")
    default:
        data.Set("country_region", item.UserCountry)
    }
    // 更新项
    if item.CountryCode != "" {
        buffer.WriteString("country_code = VALUES(country_code),")
    }
    if item.UserCountry != "" {
        buffer.WriteString("user_country = VALUES(user_country),")
    }
    if item.UserProvince != "" {
        buffer.WriteString("user_province = VALUES(user_province),")
    }
    if item.UserCity != "" {
        buffer.WriteString("user_city = VALUES(user_city),")
    }
    if item.UserArea != "" {
        buffer.WriteString("user_area = VALUES(user_area),")
    }
    if data.Get("country_region") != "" {
        buffer.WriteString("country_region = VALUES(country_region),")
    }
    buffer.WriteString("sys_version = VALUES(sys_version),")
    buffer.WriteString("sys_lang = VALUES(sys_lang),")
    buffer.WriteString("android_sys_version = VALUES(android_sys_version),")
    buffer.WriteString("app_version_code = VALUES(app_version_code),")
    buffer.WriteString("app_version_name = VALUES(app_version_name),")
    buffer.WriteString("package_name = VALUES(package_name),")
    buffer.WriteString("ch = VALUES(ch),")
    buffer.WriteString("patch_code = VALUES(patch_code)")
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

func resolveRegion(r *region.Region) (string, string) {
    var (
        countryName  string
        provinceName string
    )

    querySQL := "SELECT c.full_name,sp.cnName FROM country c JOIN sys_province sp ON c.short_name=sp.`code` " +
        "WHERE sp.r1=? AND sp.r2=? AND sp.r3=? AND sp.r4=?"
    err := db.DB().QueryRow(querySQL, r.R1, r.R2, r.R3, r.R4).Scan(&countryName, &provinceName)
    if err != nil {
        log.Err(err)
        return "", ""
    }
    return countryName, provinceName
}
