// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// LogisticsMapPoll is the golang structure for table logistics_map_poll.
type LogisticsMapPoll struct {
	Nu          string      `json:"nu"           orm:"nu"           ` // 单号
	LogisticId  string      `json:"logistic_id"  orm:"logistic_id"  ` //
	StoreId     uint        `json:"store_id"     orm:"store_id"     ` // 发放人店铺编号
	Xstatus     string      `json:"xstatus"      orm:"xstatus"      ` // 监控状态:polling:监控中，shutdown:结束，abort:中止，updateall：重新推送
	Xbillstatus string      `json:"xbillstatus"  orm:"xbillstatus"  ` // 包括got、sending、check三个状态
	Xmessage    string      `json:"xmessage"     orm:"xmessage"     ` // 监控状态相关消息
	Message     string      `json:"message"      orm:"message"      ` // 消息体
	State       int         `json:"state"        orm:"state"        ` // 快递单当前状态，默认为0在途，1揽收，2疑难，3签收，4退签，5派件，8清关，14拒签等10个主状态
	Status      int         `json:"status"       orm:"status"       ` // 通讯状态
	Condition   string      `json:"condition"    orm:"condition"    ` //
	Ischeck     int         `json:"ischeck"      orm:"ischeck"      ` // 是否签收标记，0未签收，1已签收，请忽略，明细状态请参考state字段
	Com         string      `json:"com"          orm:"com"          ` // 快递公司编码,一律用小写字母
	TrailUrl    string      `json:"trail_url"    orm:"trail_url"    ` // 轨迹地图链接
	ArrivalTime string      `json:"arrival_time" orm:"arrival_time" ` // 预计到达时间
	TotalTime   string      `json:"total_time"   orm:"total_time"   ` // 平均耗时
	RemainTime  string      `json:"remain_time"  orm:"remain_time"  ` // 到达还需多少时间
	IsLoop      bool        `json:"is_loop"      orm:"is_loop"      ` // 是否存在环路
	RouteInfo   string      `json:"route_info"   orm:"route_info"   ` //
	Data        string      `json:"data"         orm:"data"         ` //
	Param       string      `json:"param"        orm:"param"        ` //
	CreatedAt   *gtime.Time `json:"created_at"   orm:"created_at"   ` //
	UpdatedAt   *gtime.Time `json:"updated_at"   orm:"updated_at"   ` //
}
