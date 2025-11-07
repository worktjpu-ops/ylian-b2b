package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// ChainCode is the golang structure for table chain_code.
type ChainCode struct {
	OrderId            string      `json:"order_id"             ` // 订单编号
	ChainId            uint        `json:"chain_id"             ` // 门店编号
	ItemId             uint64      `json:"item_id"              ` // 订单商品编号
	ChainCode          string      `json:"chain_code"           ` // 虚拟码:pickupcode
	ChainCodeStatus    uint        `json:"chain_code_status"    ` // 虚拟码状态(ENUM): 0-未使用; 1-已使用; 2-冻结
	ChainCodeUsetime   *gtime.Time `json:"chain_code_usetime"   ` // 虚拟兑换码使用时间
	VirtualServiceDate *gtime.Time `json:"virtual_service_date" ` //
	VirtualServiceTime *gtime.Time `json:"virtual_service_time" ` //
	UserId             uint        `json:"user_id"              ` // 用户编号
	StoreId            uint        `json:"store_id"             ` // 店铺编号
	ProductValidityEnd uint        `json:"product_validity_end" ` // 失效时间
}
