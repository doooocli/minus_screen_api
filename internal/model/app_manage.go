package model

type AppVersionInfo struct {
	Id            int64  `json:"id" field:"av.id"`
	Version       string `json:"version" field:"av.version"`
	Name          string `json:"name" field:"av.name"`
	ChannelName   string `json:"channel_name" field:"cl.channel_name"`
	Channel       string `json:"channel" field:"cl.channel_id"`
	ChannelId     int64  `json:"channel_id" field:"avc.channel_id"`
	FileUrl       string `json:"file_url" field:"av.file_url"`
	FileMd5       string `json:"file_md5" field:"av.file_md5"`
	Size          string `json:"size" field:"av.size"`
	PublishTime   int64  `json:"publish_time" field:"av.publish_time"`
	PushTimeRange string `json:"push_time_range" field:"avc.push_time_range"`
	CreatedTime   int64  `json:"created_time" field:"av.created_time"`
	Status        int64  `json:"status" field:"av.status"`
	Features      string `json:"features" field:"av.features"`
}

type AppVersionInfoRet struct {
	Name        string `json:"name"`
	Version     string `json:"version"`
	Channel     string `json:"channel"`
	FileUrl     string `json:"file_url"`
	FileMd5     string `json:"file_md5"`
	Size        string `json:"size"`
	PublishTime int64  `json:"publish_time"`
	Features    string `json:"features"`
}

type AppPatchPkg struct {
	Id                  int64  `json:"id" field:"id"`
	AppVersionChannelId int64  `json:"app_version_channel_id" field:"app_version_channel_id"`
	Remark              string `json:"remark" field:"remark"`
	Name                string `json:"name" field:"name"`
	PatchCode           string `json:"patch_code" field:"patch_code"`
	ChannelId           string `json:"channel_id" field:"channel_id"`
	Version             string `json:"version" field:"version"`
	FileUrl             string `json:"file_url" field:"file_url"`
	FileMd5             string `json:"file_md5" field:"file_md5"`
	Size                string `json:"size" field:"size"`
	Status              int64  `json:"status" field:"status"`
	CreateTime          int64  `json:"create_time" field:"create_time"`
}

type AppPatchPkgRet struct {
	Name       string `json:"name"`
	PatchCode  string `json:"patch_code"`
	ChannelId  string `json:"channel_id"`
	Version    string `json:"version"`
	FileUrl    string `json:"file_url"`
	FileMd5    string `json:"file_md5"`
	Size       string `json:"size"`
	CreateTime int64  `json:"create_time"`
}

type AppPatchTask struct {
	Id            int64  `json:"id" field:"id"`
	PatchPkgId    int64  `json:"patch_pkg_id" field:"patch_pkg_id"`
	ChannelId     string `json:"channel_id" field:"channel_id"`
	Version       string `json:"version" field:"version"`
	DevId         string `json:"dev_id" field:"dev_id"`
	DevModel      string `json:"dev_model" field:"dev_model"`
	CountryRegion string `json:"country_region" field:"country_region"`
	Full          int64  `json:"full" field:"full"`
	Remark        string `json:"remark" field:"remark"`
	Status        int64  `json:"status" field:"status"`
	CreateTime    int64  `json:"create_time" field:"create_time"`
}
