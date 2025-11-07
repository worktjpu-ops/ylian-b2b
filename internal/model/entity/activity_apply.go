// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// ActivityApply is the golang structure for table activity_apply.
type ActivityApply struct {
	ActApplyId   int64       `json:"act_apply_id"   orm:"act_apply_id"   ` // 申请记录编号
	ActId        int64       `json:"act_id"         orm:"act_id"         ` // 权益卡编号
	ActName      string      `json:"act_name"       orm:"act_name"       ` // 权益卡名称
	BuyerStoreId int64       `json:"buyer_store_id" orm:"buyer_store_id" ` // 申请人店铺编号
	BuyerId      int64       `json:"buyer_id"       orm:"buyer_id"       ` // 申请人
	StoreId      int64       `json:"store_id"       orm:"store_id"       ` // 发放人店铺编号
	Phone        string      `json:"phone"          orm:"phone"          ` // 手机号
	Sex          int         `json:"sex"            orm:"sex"            ` // 性别
	Birthday     string      `json:"birthday"       orm:"birthday"       ` // 生日
	Address      string      `json:"address"        orm:"address"        ` // 地址
	Wxchat       string      `json:"wxchat"         orm:"wxchat"         ` // 微信号
	ApplyState   string      `json:"apply_state"    orm:"apply_state"    ` // 申请状态(ENUM):1-申请中;2-已同意;3-已驳回;
	CreatedAt    *gtime.Time `json:"created_at"     orm:"created_at"     ` //
	UpdatedAt    *gtime.Time `json:"updated_at"     orm:"updated_at"     ` //
}
