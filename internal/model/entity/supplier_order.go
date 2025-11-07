// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// SupplierOrder is the golang structure for table supplier_order.
type SupplierOrder struct {
	PriId          int         `json:"pri_id"          orm:"pri_id"          ` // 自增 id
	OrderId        string      `json:"order_id"        orm:"order_id"        ` // 采购订单编号
	OrderTitle     string      `json:"order_title"     orm:"order_title"     ` // 订单标题
	UserId         int64       `json:"user_id"         orm:"user_id"         ` // 操作 id
	StoreId        int64       `json:"store_id"        orm:"store_id"        ` // 采购的店铺
	OrderTime      *gtime.Time `json:"order_time"      orm:"order_time"      ` // 下单时间
	OrderAmount    float64     `json:"order_amount"    orm:"order_amount"    ` // 订单费用
	OrderDiscount  float64     `json:"order_discount"  orm:"order_discount"  ` // 商品优惠
	OtherMoney     float64     `json:"other_money"     orm:"other_money"     ` // 其他费用
	SettledAmount  float64     `json:"settled_amount"  orm:"settled_amount"  ` // 已结算金额
	Enable         bool        `json:"enable"          orm:"enable"          ` // 是否有效
	State          int         `json:"state"           orm:"state"           ` // 采购状态:同订单一样
	PayState       int         `json:"pay_state"       orm:"pay_state"       ` // 付款状态:未付款，部分付款，全部付款
	PayTime        *gtime.Time `json:"pay_time"        orm:"pay_time"        ` // 支付时间
	SupplierId     int64       `json:"supplier_id"     orm:"supplier_id"     ` // 供应商id
	SupplierName   string      `json:"supplier_name"   orm:"supplier_name"   ` // 所属供应商
	WarehouseId    int64       `json:"warehouse_id"    orm:"warehouse_id"    ` // 仓库 id
	WarehouseState int         `json:"warehouse_state" orm:"warehouse_state" ` // 未入库，部分入库，全部入库
	DeliveryTime   *gtime.Time `json:"delivery_time"   orm:"delivery_time"   ` // 交货时间
	CompleteTime   int         `json:"complete_time"   orm:"complete_time"   ` // 供应商名称
	Province       string      `json:"province"        orm:"province"        ` // 省份
	City           string      `json:"city"            orm:"city"            ` // 市
	County         string      `json:"county"          orm:"county"          ` // 县区
	ProvinceId     int         `json:"province_id"     orm:"province_id"     ` // 省编号
	CityId         int         `json:"city_id"         orm:"city_id"         ` // 市编号
	CountyId       int         `json:"county_id"       orm:"county_id"       ` // 县
	Address        string      `json:"address"         orm:"address"         ` // 详细地址
	Contact        string      `json:"contact"         orm:"contact"         ` // 联系人
	ContactNumber  string      `json:"contact_number"  orm:"contact_number"  ` // 联系电话
	Remark         string      `json:"remark"          orm:"remark"          ` // 备注
	OrderType      int         `json:"order_type"      orm:"order_type"      ` // 订单类型 采购订单10 采购退单 20
	SrcOrderId     string      `json:"src_order_id"    orm:"src_order_id"    ` // 来源订单CreatedAt      *gtime.Time `json:"created_at"      orm:"created_at"      ` //
	UpdatedAt      *gtime.Time `json:"updated_at"      orm:"updated_at"      ` //
}
