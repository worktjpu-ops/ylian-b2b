// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// StocktakingBase is the golang structure of table invoicing_stocktaking_base for DAO operations like Where/Data.
type StocktakingBase struct {
	g.Meta                 `orm:"table:invoicing_stocktaking_base, do:true"`
	AuditId                interface{} // 库存盘点编号
	WarehouseId            interface{} // 仓库编号
	WarehouseAmount        interface{} // 库存金额
	AuditAmount            interface{} // 盘点金额
	DifferenceProfitAmount interface{} // 盈亏金额
	AuditStatus            interface{} // 审核状态：0-待审核，1-已审核，2-已作废
	AuditRemark            interface{} // 备注
	StoreId                interface{} // 所属店铺
	CreatorUserId          interface{} // 制单人
	AuditUserId            interface{} // 审核人
	CreatedAt              *gtime.Time //
	UpdatedAt              *gtime.Time //
}
