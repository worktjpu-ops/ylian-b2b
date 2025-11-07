// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// Supplier is the golang structure for table supplier.
type Supplier struct {
	SupplierId         int64       `json:"supplier_id"           orm:"supplier_id"           ` // 供应商 id
	StoreId            int64       `json:"store_id"              orm:"store_id"              ` // 所属店铺
	UserId             int64       `json:"user_id"               orm:"user_id"               ` // 创建人
	Name               string      `json:"name"                  orm:"name"                  ` // 供应商名称
	Code               string      `json:"code"                  orm:"code"                  ` // 供应商编码
	Status             bool        `json:"status"                orm:"status"                ` // 状态（ENUM）10 启用 20 禁用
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
