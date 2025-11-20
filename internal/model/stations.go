package model

type Station struct {
    ChangeUUID         string `json:"changeuuid"`
    StationUUID        string `json:"stationuuid"`
    Name               string `json:"name"`
    URL                string `json:"url"`
    URLResolved        string `json:"url_resolved"`
    Homepage           string `json:"homepage"`
    Favicon            string `json:"favicon"`
    Tags               string `json:"tags"`
    Country            string `json:"country"`
    CountryCode        string `json:"countrycode"`
    State              string `json:"state"`
    Language           string `json:"language"`
    Votes              int    `json:"votes"`
    LastChangeTime     string `json:"lastchangetime"`
    Codec              string `json:"codec"`
    Bitrate            int    `json:"bitrate"`
    HLS                int    `json:"hls"`
    LastCheckOk        int    `json:"lastcheckok"`
    LastCheckTime      string `json:"lastchecktime"`
    LastCheckOkTime    string `json:"lastcheckoktime"`
    LastLocalCheckTime string `json:"lastlocalchecktime"`
    ClickTimestamp     string `json:"clicktimestamp"`
    ClickCount         int    `json:"clickcount"`
    ClickTrend         int    `json:"clicktrend"`
}

type StationData struct {
    StationUUID string `json:"stationuuid" field:"station_uuid"`
    Name        string `json:"name" field:"name"`
    URL         string `json:"url" field:"url"`
    URLResolved string `json:"url_resolved" field:"url_resolved"`
    Favicon     string `json:"favicon" field:"favicon"`
    Tags        string `json:"tags" field:"tags"`
    Country     string `json:"country" field:"country"`
    CountryCode string `json:"countrycode" field:"country_code"`
    State       string `json:"state" field:"state"`
    Language    string `json:"language" field:"language"`
    Votes       int    `json:"votes" field:"votes"`
    Codec       string `json:"codec" field:"codec"`
    ClickCount  int    `json:"clickcount" field:"click_count"`
}

type StationTData struct {
    StationUUID string `json:"stationuuid" field:"sr.station_uuid"`
    Name        string `json:"name" field:"sr.name"`
    URL         string `json:"url" field:"sr.url"`
    URLResolved string `json:"url_resolved" field:"sr.url_resolved"`
    Favicon     string `json:"favicon" field:"sr.favicon"`
    Tags        string `json:"tags" field:"sr.tags"`
    Country     string `json:"country" field:"sr.country"`
    CountryCode string `json:"countrycode" field:"sr.country_code"`
    State       string `json:"state" field:"sr.state"`
    Language    string `json:"language" field:"sr.language"`
    Votes       int    `json:"votes" field:"sr.votes"`
    Codec       string `json:"codec" field:"sr.codec"`
    ClickCount  int    `json:"clickcount" field:"sr.click_count"`
    Weight      int64  `json:"weight" field:"mtd.weight"`
}

type Check struct {
    StationUUID               string `json:"stationuuid"`
    CheckUUID                 string `json:"checkuuid"`
    Source                    string `json:"source"`
    Codec                     string `json:"codec"`
    Bitrare                   int    `json:"bitrate"`
    HLS                       int    `json:"HLS"`
    OK                        int    `json:"ok"`
    Timestamp                 string `json:"timestamp"`
    URLCache                  string `json:"urlcache"`
    MetaInfoOverridesDatabase int    `json:"metainfo_overrides_database"`
    Public                    int    `json:"public"`
    Name                      string `json:"name"`
    Description               string `json:"description"`
    Tags                      string `json:"tags"`
    CountryCode               string `json:"countrycode"`
    Homepage                  string `json:"homepage"`
    Favicon                   string `json:"favicon"`
    LoadBalancer              string `json:"loadbalancer"`
}

type StationCountry struct {
    Country      string `json:"country" field:"country"`
    CountryCode  string `json:"country_code" field:"country_code"`
    StationCount int    `json:"station_count" field:"COUNT(country) AS station_count"`
}
