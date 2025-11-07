// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
)

// WarehouseBase is the golang structure of table invoicing_warehouse_base for DAO operations like Where/Data.
type WarehouseBase struct {
	g.Meta       `orm:"table:invoicing_warehouse_base, do:true"`
	Id           interface{} // 仓库编号
	Number       interface{} // 仓库编号
	Name         interface{} // 仓库名称
	TypeId       interface{} // 仓库类型编号
	Enable       interface{} // 仓库是否启用(BOOL):0-禁用;1-启用
	IsDefault    interface{} // 仓库是否默认(BOOL):0-非默认;1-默认仓库
	ProvinceId   interface{} // 省份 id
	Province     interface{} // 省份名字
	CityId       interface{} // 城市 id
	City         interface{} // 城市名字
	CountyId     interface{} // 区县 id
	County       interface{} // 区县
	Address      interface{} // 详细地址
	Contact      interface{} // 仓库联系人
	Phone        interface{} // 仓库联系方式
	DeliveryType interface{} // 发货属性(ENUM):1-发货仓库; 0-备货仓库
	DeliveryIds  interface{} // 备货仓库编号(DOT)如果为发货仓库绑定的备货仓库编号
	StoreId      interface{} // 所属店铺
}
