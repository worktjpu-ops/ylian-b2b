package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
	"yinglianai.com/internal/model/entity"
	"yinglianai.com/utility/core/ml"
)

// StoreShippingAddress is the golang structure of table shop_store_shipping_address for DAO operations like Where/Data.
type StoreShippingAddress struct {
	g.Meta       `orm:"table:shop_store_shipping_address, do:true"`
	SsId         interface{} // 地址编号
	StoreId      interface{} // 所属店铺
	SsType       interface{} // 地址类型(ENUM):1-发货地址，2-收获地址，20-客户收货地址
	SsName       interface{} // 联系人
	SsIntl       interface{} // 国家编码
	SsMobile     interface{} // 手机号码
	SsTelephone  interface{} // 联系电话
	SsContacter  interface{} // 联系人(未启用)
	SsPostalcode interface{} // 邮编
	SsProvinceId interface{} // 省编号
	SsProvince   interface{} // 省份
	SsCityId     interface{} // 市编号
	SsCity       interface{} // 市
	SsCountyId   interface{} // 县
	SsCounty     interface{} // 县区
	SsAddress    interface{} // 详细地址:不必重复填写地区
	SsTagName    interface{} // 地址标签(ENUM):1001-家里;1002-公司
	SsLongitude  interface{} // 经度
	SsLatitude   interface{} // 纬读
	CreatedAt    *gtime.Time // 添加时间
	UpdatedAt    *gtime.Time // 更新时间
	SsIsDefault  interface{} // 默认地址(ENUM):0-否;1-是
	CustomerId   interface{} // 客户编码
}

type StoreShippingAddressListInput struct {
	ml.BaseList
	Where StoreShippingAddress // 查询条件
}

type StoreShippingAddressListOutput struct {
	Items   []*entity.StoreShippingAddress // 列表
	Page    int                            // 分页号码
	Total   int                            // 总页数
	Records int                            // 数据总数
	Size    int                            // 单页数量
}

type StoreShippingAddressListKeyOutput struct {
	Items   []interface{} // 列表
	Page    int           // 分页号码
	Total   int           // 总页数
	Records int           // 数据总数
	Size    int           // 单页数量
}
