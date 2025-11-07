package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
	"yinglianai.com/internal/model/entity"
	"yinglianai.com/utility/core/ml"
)

// OrderDeliveryAddress is the golang structure of table trade_order_delivery_address for DAO operations like Where/Data.
type OrderDeliveryAddress struct {
	g.Meta       `orm:"table:trade_order_delivery_address, do:true"`
	OrderId      interface{} // 订单编号
	DaName       interface{} // 联系人
	DaIntl       interface{} // 国家编码
	DaMobile     interface{} // 手机号码
	DaTelephone  interface{} // 联系电话
	DaProvinceId interface{} // 省编号
	DaProvince   interface{} // 省份
	DaCityId     interface{} // 市编号
	DaCity       interface{} // 市
	DaCountyId   interface{} // 县
	DaCounty     interface{} // 县区
	DaAddress    interface{} // 详细地址
	DaPostalcode interface{} // 邮政编码
	DaTagName    interface{} // 地址标签：家里、公司等等
	DaTime       *gtime.Time // 添加时间
	DaLongitude  interface{} // 经度
	DaLatitude   interface{} // 纬读
}

type OrderDeliveryAddressListInput struct {
	ml.BaseList
	Where OrderDeliveryAddress // 查询条件
}

type OrderDeliveryAddressListOutput struct {
	Items   []*entity.OrderDeliveryAddress // 列表
	Page    int                            // 分页号码
	Total   int                            // 总页数
	Records int                            // 数据总数
	Size    int                            // 单页数量
}

type OrderDeliveryAddressListKeyOutput struct {
	Items   []interface{} // 列表
	Page    int           // 分页号码
	Total   int           // 总页数
	Records int           // 数据总数
	Size    int           // 单页数量
}
