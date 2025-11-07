package account

import (
	"github.com/gogf/gf/v2/frame/g"
	"yinglianai.com/internal/model"
)

// ---------------------------------------------------------------------------------------------------------------------
// 创建店铺
// ---------------------------------------------------------------------------------------------------------------------

type SellerStoreAddReq struct {
	StoreName string `json:"store_name"               v:"required|y_store_name#请输入"` // 店铺名称
	StoreLogo string `json:"store_logo"               v:"required|url#请输入"`          // 店铺logo

	StoreProvinceId int64  `json:"store_province_id"        v:"required#请输入省份"`   // 省份
	StoreProvince   string `json:"store_province"           v:"required#请输入省份"`   // 省份
	StoreCityId     int64  `json:"store_city_id"            v:"required#请输入市"`    // 市
	StoreCity       string `json:"store_city"               v:"required#请输入市"`    // 市
	StoreCountyId   int64  `json:"store_county_id"          `                     // 县区
	StoreCounty     string `json:"store_county"             `                     // 县区
	StoreAddress    string `json:"store_address"            v:"required#请输入详细地址"` // 店铺详细地址

	CompanyContacter string `json:"company_contacter"        v:"required#请输入联系人"`  // 联系人
	CompanyPhone     string `json:"company_phone"            v:"required#请输入店铺电话"` // 店铺电话
	CompanyIntl      string `json:"company_intl"     d:"+86" v:"required#请输入国家码"`  // 电话国家码
	WxChat           string `json:"wx_chat"`                                       // 微信
}

// ---------------------------------------------------------------------------------------------------------------------
// 编辑店铺信息
// ---------------------------------------------------------------------------------------------------------------------

type SellerMyStoreEditReq struct {
	g.Meta `path:"/account/store/edit" tags:"店铺" method:"post" summary:"创建店铺"  auth:"res:SellerStore:u"`

	SellerStoreAddReq
}

type SellerMyStoreEditRes struct {
}

// ---------------------------------------------------------------------------------------------------------------------
// 店铺列表
// ---------------------------------------------------------------------------------------------------------------------

type SellerMyStoreListReq struct {
	g.Meta `path:"/account/store/list" tags:"商品" method:"get" summary:"商品列表接口" auth:"res:SellerStore:r"`

	model.PaginationInput
	Sort string `json:"sort"  d:"desc"         v:"in:desc,asc"                       dc:"排序条件" `
	Sidx string `json:"sidx"  d:"created_at"   v:"required|in:created_at"            dc:"排序字段" `

	model.TimeRange
	Search string `json:"search"      v:"y_search"` // 搜索
}

type SellerMyStoreListRes model.GlobalStoreListOutput

// ---------------------------------------------------------------------------------------------------------------------
// 店铺详情
// ---------------------------------------------------------------------------------------------------------------------

type SellerMyStoreReq struct {
	g.Meta `path:"/account/store" tags:"商品" method:"get" summary:"商品列表接口" auth:"res:SellerStore:r"`
}

type SellerMyStoreRes model.MyStoreInfoDetailVo
