package shop

import (
	"github.com/gogf/gf/v2/frame/g"
	"yinglianai.com/internal/model"
	"yinglianai.com/internal/model/entity"
)

type StoreAddressAdd struct {
	SsName       string `json:"ss_name"        dc:"联系人"          v:"required#请输入联系人"`          // 联系人
	SsIntl       string `json:"ss_intl"        dc:"国家编码"`                                      // 国家编码
	SsMobile     string `json:"ss_mobile"      dc:"手机号码"        v:"required|phone#请输入手机号码"`    // 手机号码
	SsTelephone  string `json:"ss_telephone"   dc:"联系电话"        v:"telephone"`                 // 联系电话
	SsContacter  string `json:"ss_contacter"   dc:"联系人(未启用)"`                                  // 联系人(未启用)
	SsPostalcode string `json:"ss_postalcode"  dc:"邮编"            v:"postcode"`                // 邮编
	SsProvinceId uint   `json:"ss_province_id" dc:"省编号"          v:"required#请输入省份"`           // 省编号
	SsProvince   string `json:"ss_province"    dc:"省份"            v:"required#请输入省份"`          // 省份
	SsCityId     uint   `json:"ss_city_id"     dc:"市编号"          v:"required#请输入市"`            // 市编号
	SsCity       string `json:"ss_city"        dc:"市"              v:"required#请输入市"`          // 市
	SsCountyId   uint   `json:"ss_county_id"   dc:"县"             `                            // 县
	SsCounty     string `json:"ss_county"      dc:"县区"           `                             // 县区
	SsAddress    string `json:"ss_address"     dc:"详细地址:不必重复填写地区" v:"required#请输入详细地址"`        // 详细地址:不必重复填写地区
	SsIsDefault  bool   `json:"ss_is_default"  dc:"默认地址(ENUM):0-否;1-是" v:"required#请输入是否默认地址"` // 默认地址(ENUM):0-否;1-是
	SsTagName    string `json:"ss_tag_name"    dc:"地址标签"`                                      // 地址标签
}
type BuyerDeliveryAddressEditReq struct {
	g.Meta `path:"/shop/deliveryAddress/edit" tags:"收货地址" method:"post" summary:"收货地址编辑接口"  auth:"res:BuyerDeliveryAddress:u"`

	SsId int64 `json:"ss_id"   v:"required#请输入收货地址编号"` // 收货地址编号`
	StoreAddressAdd
}

type BuyerDeliveryAddressEditRes struct{}

type BuyerDeliveryAddressAddReq struct {
	g.Meta `path:"/shop/deliveryAddress/add" tags:"收货地址" method:"post" summary:"收货地址编辑接口"  auth:"res:BuyerDeliveryAddress:c"`

	StoreAddressAdd
}

type BuyerDeliveryAddressRemoveReq struct {
	g.Meta `path:"/shop/deliveryAddress/remove" tags:"收货地址" method:"post" summary:"收货地址删除接口"   auth:"res:BuyerDeliveryAddress:d"`
	Ids    []int64 `json:"ids"   v:"required#请输入收货地址编号"` // 收货地址编号
}

type BuyerDeliveryAddressRemoveRes struct {
}

type BuyerDeliveryAddressListReq struct {
	g.Meta `path:"/shop/deliveryAddress/list" tags:"收货地址" method:"get" summary:"收货地址列表接口"  auth:"res:BuyerDeliveryAddress:r"`

	model.PaginationInput
	Sort   string `json:"sort"  d:"desc"        v:"in:desc,asc" dc:"排序条件"`
	Sidx   string `json:"sidx"  d:"created_at" v:"in:created_at,ss_is_default" dc:"排序字段"`
	Search string `json:"search"               v:"y_search"` // 搜索
}

type BuyerDeliveryAddressListRes struct {
	Items   interface{} `json:"items"    dc:"分页数据内容"`
	Page    int         `json:"page"`    // 分页号码
	Total   int         `json:"total"`   // 总页数
	Records int         `json:"records"` // 数据总数
	Size    int         `json:"size"`    // 单页数量
}

type BuyerDeliveryAddressReq struct {
	g.Meta `path:"/shop/deliveryAddress" tags:"收货地址" method:"get" summary:"收货地址列表接口"   auth:"res:BuyerDeliveryAddress:r"`

	Id string `json:"id" v:"required#请输入收货地址编号"` // 联系人
}

type BuyerDeliveryAddressRes entity.StoreShippingAddress

type BuyerDefaultDeliveryAddressReq struct {
	g.Meta `path:"/shop/defaultDeliveryAddress" tags:"收货地址" method:"get" summary:"默认收货地址列表接口"   auth:"res:BuyerDeliveryAddress:r"`
}

type BuyerDefaultDeliveryAddressRes entity.StoreShippingAddress
