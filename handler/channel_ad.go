package handler

import (
	"go.manyji.com/lib/json"
	"go.manyji.com/lib/log"
	"minus_screen_api/cache"
	"minus_screen_api/internal/common"
	"minus_screen_api/internal/server"
)

type ChannelAdHandler struct {
}

// 获取渠道广告位配置
func (h *ChannelAdHandler) Config(ctx *server.Context) (interface{}, error) {
	req := []common.CheckArgMap{
		{Key: "channel", Msg: "缺少 channel 参数"},
		{Key: "domain", Msg: "缺少 domain 参数"},
	}
	err := common.CheckArgRequired(ctx.Args, req...)
	if err != nil {
		return nil, err
	}

	res := make([]*ChannelAdUnitItem, 0)
	raw, err := cache.GetChannelAdUnitsCache(ctx.Args.Get("channel"))
	log.Info("raw = ", string(raw))
	if err != nil {
		return res, nil
	}
	ca := NewChannelAdUnits(raw)
	if ca == nil {
		return res, nil
	}
	res = ca.FilterHost(ctx.Args.Get("domain"))
	return res, nil
}

func NewChannelAdUnits(raw []byte) *ChannelAdUnits {
	c := &ChannelAdUnits{}
	err := json.Unmarshal(raw, &c)
	if err != nil {
		return nil
	}
	return c
}

type ChannelAdUnits struct {
	Data []*ChannelAdUnitItem `json:"data"`
}

func (c *ChannelAdUnits) ToString() string {
	str, err := json.Marshal(c)
	if err != nil {
		return ""
	}
	return string(str)
}

func (c *ChannelAdUnits) FilterHost(host string) []*ChannelAdUnitItem {
	s := make([]*ChannelAdUnitItem, 0)
	for _, item := range c.Data {
		if item.CheckHost(host) {
			s = append(s, item)
		}
	}
	return s
}

type ChannelAdUnitItem struct {
	ChannelId string   `json:"channel_id"`
	Position  int      `json:"position"`
	Platform  string   `json:"platform"`
	AdUnit    string   `json:"ad_unit"`
	AdScript  string   `json:"ad_script"`
	AdHtml    string   `json:"ad_html"`
	AdHosts   []string `json:"ad_hosts"`
}

func (c *ChannelAdUnitItem) CheckHost(host string) bool {
	if len(c.AdHosts) == 0 {
		return true
	}
	for _, h := range c.AdHosts {
		if h == host {
			return true
		}
	}
	return false
}
