package account

import (
	"github.com/gogf/gf/v2/frame/g"
	"yinglianai.com/internal/model"
)

// ---------------------------------------------------------------------------------------------------------------------
// 店铺审核
// ---------------------------------------------------------------------------------------------------------------------

type BuyerMyStoreAuditReq struct {
	g.Meta `path:"/account/store/audit" tags:"店铺" method:"post" summary:"审核店铺"  auth:"res:BuyerStore:u"`

	StoreId uint `json:"store_id" v:"required#请输入店铺编号"`
	BuyerStoreAddReq

	CompanyContacter       string `json:"company_contacter"        v:"required#请输入联系人"`  // 联系人
	CompanyLegalPerson     string `json:"company_legal_person"     v:"required#请输入法人姓名"` // 公司法人
	CompanyIdcard          string `json:"company_idcard"           v:"required#请输入身份证"`  // 公司法人省份证
	CompanyDoorheadPhoto   string `json:"company_doorhead_photo"   v:"url"`              // 门头照
	CompanyBusinessLicense string `json:"company_business_license" v:"url"`              // 营业执照
}

type BuyerMyStoreAuditRes struct{}

// ---------------------------------------------------------------------------------------------------------------------
// 创建店铺
// ---------------------------------------------------------------------------------------------------------------------

type BuyerStoreAddReq struct {
	StoreName       string `json:"store_name"               v:"required|y_store_name#请输入"` // 店铺名称
	StoreLogo       string `json:"store_logo"               v:"required|url#请输入"`          // 店铺logo
	StoreProvinceId int64  `json:"store_province_id"        v:"required#请输入省份"`            // 省份
	StoreProvince   string `json:"store_province"           v:"required#请输入省份"`            // 省份
	StoreCityId     int64  `json:"store_city_id"            v:"required#请输入市"`             // 市
	StoreCity       string `json:"store_city"               v:"required#请输入市"`             // 市
	StoreCountyId   int64  `json:"store_county_id"          `                              // 县区
	StoreCounty     string `json:"store_county"             `                              // 县区
	StoreAddress    string `json:"store_address"            v:"required#请输入详细地址"`          // 店铺详细地址

	CompanyLegalPerson string `json:"company_legal_person"     v:"required#请输入法人姓名"`         // 公司法人
	CompanyPhone       string `json:"company_phone"            v:"required#请输入店铺电话"`         // 店铺电话
	CompanyIntl        string `json:"company_intl"             vd:"+86" v:"required#请输入国家码"` // 电话国家码
	//CompanyContacter   string `json:"company_contacter"`                             // 联系人
}

type BuyerMyStoreAddReq struct {
	g.Meta `path:"/account/store/add" tags:"店铺" method:"post" summary:"创建店铺"  auth:"res:BuyerStore:c"`

	BuyerStoreAddReq
	EmployeeIds []uint `json:"employee_ids"` //员工ID
}

type BuyerMyStoreAddRes struct {
	StoreId uint `json:"store_id,omitempty"`
}

// ---------------------------------------------------------------------------------------------------------------------
// 编辑店铺信息
// ---------------------------------------------------------------------------------------------------------------------

type BuyerMyStoreEditReq struct {
	g.Meta `path:"/account/store/edit" tags:"店铺" method:"post" summary:"编辑店铺"  auth:"res:BuyerStore:u"`

	StoreId uint `json:"store_id" v:"required#请输入店铺编号"`
	BuyerStoreAddReq
}

type BuyerMyStoreEditRes struct {
}

// 编辑联系信息
type BuyerMyStoreEditInfoReq struct {
	g.Meta           `path:"/account/store/info/edit" tags:"店铺" method:"post" summary:"编辑门店联系信息"  auth:"res:BuyerStore:u"`
	CompanyContacter string `json:"company_contacter"        v:"required#请输入联系人"`  // 联系人
	CompanyPhone     string `json:"company_phone"            v:"required#请输入门店电话"` // 联系电话
	//StoreProvinceId  int64  `json:"store_province_id"        v:"required#请输入省份"`   // 省份ID
	//StoreProvince    string `json:"store_province"           v:"required#请输入省份"`   // 省份
	//StoreCityId      int64  `json:"store_city_id"            v:"required#请输入市"`    // 市ID
	//StoreCity        string `json:"store_city"               v:"required#请输入市"`    // 市
	//StoreCountyId    int64  `json:"store_county_id"          `                     // 县区ID
	//StoreCounty      string `json:"store_county"             `                     // 县区
	//StoreAddress     string `json:"store_address"            v:"required#请输入详细地址"` // 门店详细地址
}

type BuyerMyStoreEditInfoRes struct {
}

// ---------------------------------------------------------------------------------------------------------------------
// 编辑店铺信息
// ---------------------------------------------------------------------------------------------------------------------

type BuyerMyStoreRemoveReq struct {
	g.Meta `path:"/account/store/remove" tags:"店铺" method:"post" summary:"删除店铺"  auth:"res:BuyerStore:d"`

	Ids []uint `json:"ids" v:"required#请输入店铺编号"`
}

type BuyerMyStoreRemoveRes struct {
}

// ---------------------------------------------------------------------------------------------------------------------
// 店铺列表
// ---------------------------------------------------------------------------------------------------------------------

type BuyerMyStoreListReq struct {
	g.Meta `path:"/account/store/list" tags:"店铺" method:"get" summary:"店铺列表接口" auth:"res:BuyerStore:r"`

	model.PaginationInput
	Sort string `json:"sort"  d:"desc"         v:"in:desc,asc"                       dc:"排序条件" `
	Sidx string `json:"sidx"  d:"created_at"   v:"required|in:created_at"            dc:"排序字段" `

	model.TimeRange
	Search string `json:"search"      v:"y_search"` // 搜索
}

type BuyerMyStoreListRes model.GlobalStoreListOutput

// ---------------------------------------------------------------------------------------------------------------------
// 店铺列表
// ---------------------------------------------------------------------------------------------------------------------

type BuyerMyStoreListByUserReq struct {
	g.Meta `path:"/account/store/list_by_user" tags:"店铺" method:"get" summary:"店铺列表接口" auth:"res:BuyerStore:r"`
}

type BuyerMyStoreListByUserRes struct {
	Items interface{} `json:"items"    dc:"列表数据内容"`
}

// ---------------------------------------------------------------------------------------------------------------------
// 店铺详情
// ---------------------------------------------------------------------------------------------------------------------

type BuyerMyStoreReq struct {
	g.Meta `path:"/account/store" tags:"店铺" method:"get" summary:"单个店铺接口" auth:"res:BuyerStore:r"`

	StoreId uint `json:"store_id" v:"required#请输入店铺编号"`
}

type BuyerMyStoreRes model.MyStoreInfoDetailVo
