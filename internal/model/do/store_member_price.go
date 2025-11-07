// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
	"yinglianai.com/internal/model/entity"
	"yinglianai.com/utility/core/ml"
)

// StoreMemberPrice is the golang structure of table shop_store_member_price for DAO operations like Where/Data.
type StoreMemberPrice struct {
	g.Meta      `orm:"table:shop_store_member_price, do:true"`
	Id          interface{} // 会员价编号
	StoreId     interface{} // 供应商编号
	TagId       interface{} // 客户标签编号
	ItemId      interface{} // 商品SKU编号
	ProductId   interface{} // 商品S编号
	UnitId      interface{} // 单位编码
	MemberPrice interface{} // 协议价
	CreatedAt   *gtime.Time //
	UpdatedAt   *gtime.Time //
}

type StoreMemberPriceListInput struct {
	ml.BaseList
	Where StoreMemberPrice // 查询条件
}

type StoreMemberPriceListOutput struct {
	Items   []*entity.StoreMemberPrice // 列表
	Page    int                        // 分页号码
	Total   int                        // 总页数
	Records int                        // 数据总数
	Size    int                        // 单页数量
}
