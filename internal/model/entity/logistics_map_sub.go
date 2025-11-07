// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// LogisticsMapSub is the golang structure for table logistics_map_sub.
type LogisticsMapSub struct {
	Number       string      `json:"number"         orm:"number"       ` // 快递单号
	LogisticId   string      `json:"logistic_id"    orm:"logistic_id"  ` // 出货单编号
	StoreId      uint        `json:"store_id"       orm:"store_id"     ` // 发放人店铺编号
	Key          string      `json:"key"            orm:"key"          ` // 授权码
	Company      string      `json:"company"        orm:"company"      ` // 订阅的快递公司的编码
	From         string      `json:"from"           orm:"from"         ` // 寄件地址
	To           string      `json:"to"             orm:"to"           ` // 收件地址
	Callbackurl  string      `json:"callbackurl"    orm:"callbackurl"  ` // 回调接口
	Salt         string      `json:"salt"           orm:"salt"         ` // 签名用随机字符串
	Phone        string      `json:"phone"          orm:"phone"        ` // 收寄件人的移动电话号码
	Mapconfigkey string      `json:"map_config_key" orm:"mapConfigKey" ` // 地图轨迹模板id
	Resultv2     string      `json:"resultv_2"      orm:"resultv2"     ` // 表示开通行政区域解析功能。空：关闭（默认），3：开通行政区域解析功能以及物流轨迹增加物流状态名称 5: 开通行政解析功能以及物流轨迹增加物流高级状态名称、状态值并且返回出发、目的及当前城市信息
	ReturnCode   string      `json:"return_code"    orm:"return_code"  ` // 返回状态码
	Message      string      `json:"message"        orm:"message"      ` //
	CreatedAt    *gtime.Time `json:"created_at"     orm:"created_at"   ` //
	UpdatedAt    *gtime.Time `json:"updated_at"     orm:"updated_at"   ` //
}
