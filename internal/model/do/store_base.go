package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// StoreBase is the golang structure of table shop_store_base for DAO operations like Where/Data.
type StoreBase struct {
	g.Meta                 `orm:"table:shop_store_base, do:true"`
	StoreId                interface{} // 店铺编号
	StoreName              interface{} // 店铺名称
	StoreLogo              interface{} // 店铺logo
	StoreGradeId           interface{} // 店铺等级
	StoreIsSelfsupport     interface{} // 是否自营(ENUM): 1-自营;0-非自营
	StoreType              interface{} // 店铺类型(ENUM): 1-卖家店铺; 2-供应商店铺
	StoreIsOpen            interface{} // 店铺状态(BOOL):0-关闭;  1-运营中
	StoreCategoryId        interface{} // 店铺分类编号
	StoreLatitude          interface{} // 纬度
	StoreLongitude         interface{} // 经度
	StoreDeliverDistrictId []int       // 配送区域(DOT)
	StoreCircle            interface{} // 所属商圈(DOT)
	CreatedAt              *gtime.Time //
	UpdatedAt              *gtime.Time //
}
