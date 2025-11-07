package model

import (
	"github.com/gogf/gf/v2/os/gtime"
	"yinglianai.com/internal/model/do"
	"yinglianai.com/utility/core/ml"
)

type SupplierListVo struct {
	SupplierId         int64       `json:"supplier_id"           orm:"supplier_id"           ` // 供应商 id
	StoreId            uint        `json:"store_id"              orm:"store_id"              ` // 所属店铺
	UserId             uint        `json:"user_id"               orm:"user_id"               ` // 创建人
	Name               string      `json:"name"                  orm:"name"                  ` // 供应商名称
	Code               string      `json:"code"                  orm:"code"                  ` // 供应商编码
	Status             bool        `json:"status"                orm:"status"                ` // 状态
	ProvinceId         int64       `json:"province_id"           orm:"province_id"           ` // 省份 id
	Province           string      `json:"province"              orm:"province"              ` // 省份名字
	CityId             int64       `json:"city_id"               orm:"city_id"               ` // 城市 id
	City               string      `json:"city"                  orm:"city"                  ` // 城市名字
	CountyId           int64       `json:"county_id"             orm:"county_id"             ` // 区县 id
	County             string      `json:"county"                orm:"county"                ` // 区县
	Address            string      `json:"address"               orm:"address"               ` // 详细地址
	Contact            string      `json:"contact"               orm:"contact"               ` // 联系人
	ContactNumber      string      `json:"contact_number"        orm:"contact_number"        ` // 联系电话
	Wechat             string      `json:"wechat"                orm:"wechat"                ` // 微信号
	QqNumber           string      `json:"qq_number"             orm:"qq_number"             ` // QQ号
	Email              string      `json:"email"                 orm:"email"                 ` // 电子邮箱
	IsSupplyAllProduct bool        `json:"is_supply_all_product" orm:"is_supply_all_product" ` // 是否供应所有商品
	SupplyProductCount int         `json:"supply_product_count"  orm:"supply_product_count"  ` // 供应商品数量
	Remark             string      `json:"remark"                orm:"remark"                ` // 备注
	CreatedAt          *gtime.Time `json:"created_at"            orm:"created_at"            ` // 创建时间
	UpdatedAt          *gtime.Time `json:"updated_at"            orm:"updated_at"            ` // 更新时间
}

type SupplierListInput struct {
	ml.BaseList
	Search  string `json:"search"  `
	StoreId uint   `json:"store_id"` // 店铺编号
	Status  *bool  `json:"status"  ` // 状态
}

type SupplierListOutput = ml.Pagination[*SupplierListVo]

type SupplierCreateInput = SupplierListVo

type SupplierEditInput = SupplierListVo

type SupplierManageListInput struct {
	ml.BaseList
	Where          do.SupplierManage // 查询条件
	StoreNameLike  string
	TagNameLike    string
	StartTime      *gtime.Time `json:"start_time" dc:"开始日期" v:"date-format:Y-m-d H:i:s#时间格式错误"`
	EndTime        *gtime.Time `json:"end_time"   dc:"开始日期" v:"date-format:Y-m-d H:i:s#时间格式错误"`
	ActiveUserType string      `json:"active_user_type"  where:"EQ"`
	StoreType      int         `json:"store_type"  d:"1"              ` // 店铺类型: 1-卖家店铺; 11-卖家集团；2-供应商店铺；22-供应商集团
}

// SupplierManage is the golang structure for table shop_store_base, shop_store_info.
type SupplierManage struct {
	StoreId                uint   `json:"store_id"              `               // 供应商编号
	StoreName              string `json:"store_name"            `               // 供应商名称
	StoreAddress           string `json:"store_address"            `            // 供应商地址
	CompanyContacter       string `json:"company_contacter"            `        // 供应商联系人
	CompanyPhone           string `json:"company_phone"            `            // 供应商联系电话
	CompanyBusinessLicense string `json:"company_business_license"            ` // 供应商营业执照

	StoreType       uint   `json:"store_type"               `  // 店铺类型(ENUM): 1-卖家店铺; 2-供应商店铺
	StoreLogo       string `json:"store_logo"               `  // 店铺logo
	StoreProvinceId int64  `json:"store_province_id"        `  // 省份
	StoreProvince   string `json:"store_province"           `  // 省份
	StoreCityId     int64  `json:"store_city_id"            `  // 市
	StoreCity       string `json:"store_city"               `  // 市
	StoreCountyId   int64  `json:"store_county_id"          `  // 县区
	StoreCounty     string `json:"store_county"             `  // 县区
	StoreStateId    string `json:"store_state_id"          `   //审核状态
	StoreIsOpen     bool   `json:"store_is_open"             ` //禁用、启用状态

	CompanyNature string `json:"company_nature"             ` // 公司性质：1010 厂商;1020 经销商;1030 代理商;1040 分销商;1050 个体户;1060 农业生产基地;1070 农业合作社;1080 农民经纪人;1090 其他
	CompanyType   string `json:"company_type"               ` // 供应商公司类型: 10 企业商户;20 小微商户

	CompanyExpInfo string `json:"company_exp_info"               ` // 额外信息

	IsEnableAudit bool   `json:"is_enable_audit"             ` //给供应商开启认证审核特权，开启，则其添加的采购商免认证审核
	TagName       string `json:"tag_name"`                     //供应商标签
}

type SupplierManageListOutput struct {
	Items   []*SupplierManage // 列表
	Page    int               // 分页号码
	Total   int               // 总页数
	Records int               // 数据总数
	Size    int               // 单页数量
}
