package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// ConsumeCombine is the golang structure for table consume_combine.
type ConsumeCombine struct {
	CtcId     string      `json:"ctc_id"     orm:"ctc_id"     ` // 交易编号-每次支付重新生成
	OrderIds  string      `json:"order_ids"  orm:"order_ids"  ` // 订单编号(DOT),最多支32 个
	ExtParam  string      `json:"ext_param"  orm:"ext_param"  ` // 预留字段，扩展参数
	CreatedAt *gtime.Time `json:"created_at" orm:"created_at" ` // 创建时间
	UpdatedAt *gtime.Time `json:"updated_at" orm:"updated_at" ` // 更新时间
}
