// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"yinglianai.com/internal/model/entity"
	"yinglianai.com/utility/core/ml"
)

// OrderLogisticsAddress is the golang structure of table trade_order_logistics_address for DAO operations like Where/Data.
type OrderLogisticsAddress struct {
	g.Meta      `orm:"table:trade_order_logistics_address, do:true"`
	Id          interface{} // 发货地址编号
	AddressType interface{} // 地址类型：shipping 发货地址；return 退货地址
	LogisticId  interface{} //
	OrderId     interface{} // 订单编号
	Name        interface{} // 联系人
	Intl        interface{} // 国家编码
	Mobile      interface{} // 手机号码
	Telephone   interface{} // 联系电话
	ProvinceId  interface{} // 省编号
	Province    interface{} // 省份
	CityId      interface{} // 市编号
	City        interface{} // 市
	CountyId    interface{} // 县
	County      interface{} // 县区
	Address     interface{} // 详细地址
	Postalcode  interface{} // 邮政编码
}

type OrderLogisticsAddressListInput struct {
	ml.BaseList
	Where OrderLogisticsAddress // 查询条件
}

type OrderLogisticsAddressListOutput struct {
	Items   []*entity.OrderLogisticsAddress // 列表
	Page    int                             // 分页号码
	Total   int                             // 总页数
	Records int                             // 数据总数
	Size    int                             // 单页数量
}
