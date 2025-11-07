// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// SupplierOrder is the golang structure of table stock_supplier_order for DAO operations like Where/Data.
type SupplierOrder struct {
	g.Meta         `orm:"table:stock_supplier_order, do:true"`
	PriId          interface{} // 自增 id
	OrderId        interface{} // 采购订单编号
	OrderTitle     interface{} // 订单标题
	UserId         interface{} // 操作 id
	StoreId        interface{} // 采购的店铺
	OrderTime      *gtime.Time // 下单时间
	OrderAmount    interface{} // 订单费用
	OrderDiscount  interface{} // 商品优惠
	OtherMoney     interface{} // 其他费用
	SettledAmount  interface{} // 已结算金额
	Enable         interface{} // 是否有效
	State          interface{} // 采购状态:同订单一样
	PayState       interface{} // 付款状态:未付款，部分付款，全部付款
	PayTime        *gtime.Time // 支付时间
	SupplierId     interface{} // 供应商id
	SupplierName   interface{} // 所属供应商
	WarehouseId    interface{} // 仓库 id
	WarehouseState interface{} // 未入库，部分入库，全部入库
	DeliveryTime   *gtime.Time // 交货时间
	CompleteTime   interface{} // 供应商名称
	Province       interface{} // 省份
	City           interface{} // 市
	County         interface{} // 县区
	ProvinceId     interface{} // 省编号
	CityId         interface{} // 市编号
	CountyId       interface{} // 县
	Address        interface{} // 详细地址
	Contact        interface{} // 联系人
	ContactNumber  interface{} // 联系电话
	Remark         interface{} // 备注
	OrderType      interface{} // 订单类型 采购订单10 采购退单 20
	SrcOrderId     interface{} // 来源订单
	CreatedAt      *gtime.Time //
	UpdatedAt      *gtime.Time //
}
