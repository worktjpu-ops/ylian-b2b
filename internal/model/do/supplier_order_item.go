// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// SupplierOrderItem is the golang structure of table stock_supplier_order_item for DAO operations like Where/Data.
type SupplierOrderItem struct {
	g.Meta              `orm:"table:stock_supplier_order_item, do:true"`
	OrderItemId         interface{} // 编号
	OrderId             interface{} // 订单编号
	SupplierId          interface{} // 供应商编号
	StoreId             interface{} // 卖家店铺编号
	ProductId           interface{} // 产品编号
	ProductName         interface{} // 商品名称
	ItemId              interface{} // 货品编号
	ItemName            interface{} // 商品名称
	UnitId              interface{} // 单位
	CategoryId          interface{} // 分类编号
	UnitPrice           interface{} // 商品价格单价
	SalePrice           interface{} // 商品实际成交价单价
	Quantity            interface{} // 商品数量
	SignQuantity        interface{} // 签收入库数量
	SignPendingQuantity interface{} // 待签收数量
	SignSignMoney       interface{} // 商品数量
	ItemImage           interface{} // 商品图片
	ReturnNum           interface{} // 退货数量
	ReturnSubtotal      interface{} // 退款总额
	ReturnAgreeAmount   interface{} // 退款金额:同意额度
	Amount              interface{} // 商品实际总金额: sale_price * quantity
	Remark              interface{} // 备注
	OrderType           interface{} // 订单类型 采购订单10 采购退单 20
	SrcOrderId          interface{} // 来源订单
	ReturnAgreeNum      interface{} // 同意退货数量
	CreatedAt           *gtime.Time //
	UpdatedAt           *gtime.Time //
}
