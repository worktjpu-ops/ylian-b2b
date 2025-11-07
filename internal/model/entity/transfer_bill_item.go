// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// TransferBillItem is the golang structure for table transfer_bill_item.
type TransferBillItem struct {
	BillPriId       int64       `json:"bill_pri_id"       orm:"bill_pri_id"       ` //
	BillId          string      `json:"bill_id"           orm:"bill_id"           ` // 转仓单
	FromWarehouseId int64       `json:"from_warehouse_id" orm:"from_warehouse_id" ` // 转出仓库
	ToWarehouseId   int64       `json:"to_warehouse_id"   orm:"to_warehouse_id"   ` // 转入仓库
	StoreId         int64       `json:"store_id"          orm:"store_id"          ` // 店铺编号
	CategoryId      uint        `json:"category_id"       orm:"category_id"       ` // 产品分类
	ProductId       int64       `json:"product_id"        orm:"product_id"        ` // 产品编号
	ItemId          uint64      `json:"item_id"           orm:"item_id"           ` // 货品编号
	UnitId          int64       `json:"unit_id"           orm:"unit_id"           ` // 单位编号
	ItemName        string      `json:"item_name"         orm:"item_name"         ` // 商品名称
	State           int         `json:"state"             orm:"state"             ` // 状态: 10-待审核;20-已转出审核；30-已转入审核40-已删除；50-作废
	Quantity        float64     `json:"quantity"          orm:"quantity"          ` // 商品数量
	UnitPrice       float64     `json:"unit_price"        orm:"unit_price"        ` // 单价
	Subtotal        float64     `json:"subtotal"          orm:"subtotal"          ` // 小计
	Remark          string      `json:"remark"            orm:"remark"            ` // 备注
	CreatedAt       *gtime.Time `json:"created_at"        orm:"created_at"        ` //
	UpdatedAt       *gtime.Time `json:"updated_at"        orm:"updated_at"        ` //
}
