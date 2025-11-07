// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// OrderReturnLog is the golang structure of table trade_order_return_log for DAO operations like Where/Data.
type OrderReturnLog struct {
	g.Meta        `orm:"table:trade_order_return_log, do:true"`
	ReturnLogId   interface{} // 售后日志ID
	OrderId       interface{} // 订单ID
	ReturnId      interface{} // 申请的return ID
	ServiceTypeId interface{} // 服务类型(ENUM):1-退款;2-退货;3-换货;4-维修
	StoreType     interface{} // 店铺类型
	StoreId       interface{} // 店铺ID
	UserId        interface{} // 用户ID
	ApplyState    interface{} // 申请状态，10 申请中; 20 已同意; 30 已拒绝
	AuditRemark   interface{} // 审核备注内容
	CreatedAt     *gtime.Time // 创建时间
}
