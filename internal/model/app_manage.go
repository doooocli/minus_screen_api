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
