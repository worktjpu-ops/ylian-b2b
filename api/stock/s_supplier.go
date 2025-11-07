package stock

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
	"yinglianai.com/internal/model"
	"yinglianai.com/utility/core/ml"
)

// ---------------------------------------------------------------------------------------------------------------------
// 供应商管理: 列表
// ---------------------------------------------------------------------------------------------------------------------

type SupplierList struct {
	SupplierId         int64       `json:"supplier_id"           ` // 供应商 id
	StoreId            int64       `json:"store_id"              ` // 所属店铺
	UserId             int64       `json:"user_id"               ` // 创建人
	Name               string      `json:"name"                  ` // 供应商名称
	Code               string      `json:"code"                  ` // 供应商编码
	Status             bool        `json:"status"                ` // 状态
	ProvinceId         int64       `json:"province_id"           ` // 省份 id
	Province           string      `json:"province"              ` // 省份名字
	CityId             int64       `json:"city_id"               ` // 城市 id
	City               string      `json:"city"                  ` // 城市名字
	CountyId           int64       `json:"county_id"             ` // 区县 id
	County             string      `json:"county"                ` // 区县
	Address            string      `json:"address"               ` // 详细地址
	Contact            string      `json:"contact"               ` // 联系人
	ContactNumber      string      `json:"contact_number"        ` // 联系电话
	Wechat             string      `json:"wechat"                ` // 微信号
	QqNumber           string      `json:"qq_number"             ` // QQ号
	Email              string      `json:"email"                 ` // 电子邮箱
	IsSupplyAllProduct bool        `json:"is_supply_all_product" ` // 是否供应所有商品
	SupplyProductCount int         `json:"supply_product_count"  ` // 供应商品数量
	Remark             string      `json:"remark"                ` // 备注
	CreatedAt          *gtime.Time `json:"created_at"            ` // 创建时间
	UpdatedAt          *gtime.Time `json:"updated_at"            ` // 更新时间
}

type SellerSupplierListReq struct {
	g.Meta `path:"/stock/supplier/list" tags:"供应商管理" method:"get" summary:"供应商管理列表接口" auth:"res:SellerSupplier:r"`

	model.PaginationInput
	Sort string `json:"sort"  d:"desc"         v:"in:desc,asc"                       dc:"排序条件" `
	Sidx string `json:"sidx"  d:"created_at"   v:"required|in:created_at"            dc:"排序字段" `

	Search string `json:"search"      v:"y_search"`  // 搜索
	Status *bool  `json:"status"                   ` // 过滤是否启用
}

type SellerSupplierListRes ml.Pagination[*SupplierList]

// ---------------------------------------------------------------------------------------------------------------------
// 供应商管理: 新增
// ---------------------------------------------------------------------------------------------------------------------

type SupplierListVo struct {
	Name               string `json:"name"                     v:"required#请输入供应商名称"               `
	Code               string `json:"code"`
	Status             bool   `json:"status"                   v:"required#请选择状态"             `
	ProvinceId         int64  `json:"province_id"`
	Province           string `json:"province"`
	CityId             int64  `json:"city_id"`
	City               string `json:"city"`
	CountyId           int64  `json:"county_id"`
	County             string `json:"county"   `
	Address            string `json:"address" `
	Contact            string `json:"contact" `
	ContactNumber      string `json:"contact_number"           v:"phone#请输入正确手机号码"     `
	Wechat             string `json:"wechat"                                `
	QqNumber           string `json:"qq_number"                v:"qq#请输入正确的QQ号"          `
	Email              string `json:"email"                    v:"email#请输入正确的电子邮箱"              `
	IsSupplyAllProduct bool   `json:"is_supply_all_product"     `
	SupplyProductCount int    `json:"supply_product_count"     `
	Remark             string `json:"remark"`
}

type SellerSupplierAddReq struct {
	g.Meta `path:"/stock/supplier/add" tags:"供应商管理" method:"post" summary:"供应商管理新增接口" auth:"res:SellerSupplier:c"`
	SupplierListVo
}

type SellerSupplierAddRes struct {
	SupplierId uint `json:"supplier_id,omitempty"`
}

// ---------------------------------------------------------------------------------------------------------------------
// 编辑供应商信息
// ---------------------------------------------------------------------------------------------------------------------

type SellerSupplierEditReq struct {
	g.Meta `path:"/stock/supplier/edit" tags:"供应商管理" method:"post" summary:"供应商管理修改接口" auth:"res:SellerSupplier:u"`

	SupplierId uint `json:"supplier_id" v:"required#请输入供应商编码"`
	SupplierListVo
}

type SellerSupplierEditRes struct{}

// ---------------------------------------------------------------------------------------------------------------------
// 查询供应商信息
// ---------------------------------------------------------------------------------------------------------------------

type SellerSupplierGetOneReq struct {
	g.Meta     `path:"/stock/supplier/one" tags:"供应商管理" method:"get" summary:"供应商管理详情接口" auth:"res:SellerSupplier:r"`
	SupplierId uint `json:"supplier_id" v:"required#请输入供应商编码"`
}

type SellerSupplierGetOneRes model.SupplierListVo
