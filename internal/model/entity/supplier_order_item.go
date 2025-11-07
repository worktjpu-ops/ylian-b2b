// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// SupplierOrderItem is the golang structure for table supplier_order_item.
type SupplierOrderItem struct {
	OrderItemId         int64       `json:"order_item_id"         orm:"order_item_id"         ` // 编号
	OrderId             string      `json:"order_id"              orm:"order_id"              ` // 订单编号
	SupplierId          int64       `json:"supplier_id"           orm:"supplier_id"           ` // 供应商编号
	StoreId             int64       `json:"store_id"              orm:"store_id"              ` // 卖家店铺编号
	ProductId           int64       `json:"product_id"            orm:"product_id"            ` // 产品编号
	ProductName         string      `json:"product_name"          orm:"product_name"          ` // 商品名称
	ItemId              uint64      `json:"item_id"               orm:"item_id"               ` // 货品编号
	ItemName            string      `json:"item_name"             orm:"item_name"             ` // 商品名称
	UnitId              int64       `json:"unit_id"               orm:"unit_id"               ` // 单位
	CategoryId          uint        `json:"category_id"           orm:"category_id"           ` // 分类编号
	UnitPrice           float64     `json:"unit_price"            orm:"unit_price"            ` // 商品价格单价
	SalePrice           float64     `json:"sale_price"            orm:"sale_price"            ` // 商品实际成交价单价
	Quantity            float64     `json:"quantity"              orm:"quantity"              ` // 商品数量
	SignQuantity        float64     `json:"sign_quantity"         orm:"sign_quantity"         ` // 签收入库数量
	SignPendingQuantity float64     `json:"sign_pending_quantity" orm:"sign_pending_quantity" ` // 待签收数量
	SignSignMoney       float64     `json:"sign_sign_money"       orm:"sign_sign_money"       ` // 商品数量
	ItemImage           string      `json:"item_image"            orm:"item_image"            ` // 商品图片
	ReturnNum           int         `json:"return_num"            orm:"return_num"            ` // 退货数量
	ReturnSubtotal      float64     `json:"return_subtotal"       orm:"return_subtotal"       ` // 退款总额
	ReturnAgreeAmount   float64     `json:"return_agree_amount"   orm:"return_agree_amount"   ` // 退款金额:同意额度
	Amount              float64     `json:"amount"                orm:"amount"                ` // 商品实际总金额: sale_price * quantity
	Remark              string      `json:"remark"                orm:"remark"                ` // 备注
	OrderType           int         `json:"order_type"            orm:"order_type"            ` // 订单类型 采购订单10 采购退单 20
	SrcOrderId          string      `json:"src_order_id"          orm:"src_order_id"          ` // 来源订单
	ReturnAgreeNum      int         `json:"return_agree_num"      orm:"return_agree_num"      ` // 同意退货数量
	CreatedAt           *gtime.Time `json:"created_at"            orm:"created_at"            ` //
	UpdatedAt           *gtime.Time `json:"updated_at"            orm:"updated_at"            ` //
}
