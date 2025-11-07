// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// TransferBillItem is the golang structure of table stock_transfer_bill_item for DAO operations like Where/Data.
type TransferBillItem struct {
	g.Meta          `orm:"table:stock_transfer_bill_item, do:true"`
	BillPriId       interface{} //
	BillId          interface{} // 转仓单
	FromWarehouseId interface{} // 转出仓库
	ToWarehouseId   interface{} // 转入仓库
	StoreId         interface{} // 店铺编号
	CategoryId      interface{} // 产品分类
	ProductId       interface{} // 产品编号
	ItemId          interface{} // 货品编号
	UnitId          interface{} // 单位编号
	ItemName        interface{} // 商品名称
	State           interface{} // 状态: 10-待审核;20-已转出审核；30-已转入审核40-已删除；50-作废
	Quantity        interface{} // 商品数量
	UnitPrice       interface{} // 单价
	Subtotal        interface{} // 小计
	Remark          interface{} // 备注
	CreatedAt       *gtime.Time //
	UpdatedAt       *gtime.Time //
}
