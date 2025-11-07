// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// TransferBill is the golang structure of table stock_transfer_bill for DAO operations like Where/Data.
type TransferBill struct {
	g.Meta          `orm:"table:stock_transfer_bill, do:true"`
	PriId           interface{} //
	BillId          interface{} // 卡编号
	FromWarehouseId interface{} // 用户编号
	ToWarehouseId   interface{} // 操作用户
	Amount          interface{} // 自定义账户编码
	Remark          interface{} // 卡号账户名称
	ApproverId      interface{} // 银行名称
	ApproveTime     *gtime.Time // 银行卡卡号
	OutApproverId   interface{} // 开户支行名称
	OutApproveTime  *gtime.Time // 银行预留手机号
	CreatorId       interface{} // 开户省份编号
	StoreId         interface{} // 店铺 id
	State           interface{} // 状态: 10-待审核;20-已转出审核；30-已转入审核40-已删除；50-作废
	CreatedAt       *gtime.Time //
	UpdatedAt       *gtime.Time //
}
