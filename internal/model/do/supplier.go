// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// Supplier is the golang structure of table stock_supplier for DAO operations like Where/Data.
type Supplier struct {
	g.Meta             `orm:"table:stock_supplier, do:true"`
	SupplierId         interface{} // 供应商 id
	StoreId            interface{} // 所属店铺
	UserId             interface{} // 创建人
	Name               interface{} // 供应商名称
	Code               interface{} // 供应商编码
	Status             interface{} // 状态（ENUM）10 启用 20 禁用
	ProvinceId         interface{} // 省份 id
	Province           interface{} // 省份名字
	CityId             interface{} // 城市 id
	City               interface{} // 城市名字
	CountyId           interface{} // 区县 id
	County             interface{} // 区县
	Address            interface{} // 详细地址
	Contact            interface{} // 联系人
	ContactNumber      interface{} // 联系电话
	Wechat             interface{} // 微信号
	QqNumber           interface{} // QQ号
	Email              interface{} // 电子邮箱
	IsSupplyAllProduct interface{} // 是否供应所有商品
	SupplyProductCount interface{} // 供应商品数量
	Remark             interface{} // 备注
	CreatedAt          *gtime.Time // 创建时间
	UpdatedAt          *gtime.Time // 更新时间
}

// SupplierManage is the golang structure of table shop_store_base, shop_store_info for DAO operations like Where/Data.
type SupplierManage struct {
	//g.Meta       `orm:"table:shop_store_base, do:true"` //bran.ox
	StoreId                interface{} // 采购商编号
	StoreName              interface{} // 采购商名称
	StoreAddress           interface{} // 采购商地址
	CompanyContacter       interface{} // 采购商联系人
	CompanyPhone           interface{} //联系电话
	CompanyBusinessLicense interface{} //营业执照

	StoreType       interface{} // 店铺类型(ENUM): 1-卖家店铺; 2-供应商店铺
	StoreLogo       interface{} // 店铺logo
	StoreProvinceId interface{} // 省份
	StoreProvince   interface{} // 省份
	StoreCityId     interface{} // 市
	StoreCity       interface{} // 市
	StoreCountyId   interface{} // 县区
	StoreCounty     interface{} // 县区

	CompanyNature interface{} // 公司性质：1010 厂商;1020 经销商;1030 代理商;1040 分销商;1050 个体户;1060 农业生产基地;1070 农业合作社;1080 农民经纪人;1090 其他
	CompanyType   interface{} // 供应商公司类型: 10 企业商户;20 小微商户

	CompanyExpInfo interface{} //额外认证信息
	StoreStateId   interface{} //审核信息
	StoreIsOpen    interface{} //禁用、启用状态
	IsEnableAudit  interface{} //供应商的认证审核特权
}
