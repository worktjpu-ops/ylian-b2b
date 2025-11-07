// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// TransferBill is the golang structure for table transfer_bill.
type TransferBill struct {
	PriId           int64       `json:"pri_id"            orm:"pri_id"            ` //
	BillId          string      `json:"bill_id"           orm:"bill_id"           ` // 卡编号
	FromWarehouseId int64       `json:"from_warehouse_id" orm:"from_warehouse_id" ` // 用户编号
	ToWarehouseId   int64       `json:"to_warehouse_id"   orm:"to_warehouse_id"   ` // 操作用户
	Amount          float64     `json:"amount"            orm:"amount"            ` // 自定义账户编码
	Remark          string      `json:"remark"            orm:"remark"            ` // 卡号账户名称
	ApproverId      int64       `json:"approver_id"       orm:"approver_id"       ` // 银行名称
	ApproveTime     *gtime.Time `json:"approve_time"      orm:"approve_time"      ` // 银行卡卡号
	OutApproverId   int64       `json:"out_approver_id"   orm:"out_approver_id"   ` // 开户支行名称
	OutApproveTime  *gtime.Time `json:"out_approve_time"  orm:"out_approve_time"  ` // 银行预留手机号
	CreatorId       int64       `json:"creator_id"        orm:"creator_id"        ` // 开户省份编号
	StoreId         int64       `json:"store_id"          orm:"store_id"          ` // 店铺 id
	State           int         `json:"state"             orm:"state"             ` // 状态: 10-待审核;20-已转出审核；30-已转入审核40-已删除；50-作废
	CreatedAt       *gtime.Time `json:"created_at"        orm:"created_at"        ` //
	UpdatedAt       *gtime.Time `json:"updated_at"        orm:"updated_at"        ` //
}
