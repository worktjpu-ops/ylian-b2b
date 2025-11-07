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

// StoreProtocolPrice is the golang structure of table shop_store_protocol_price for DAO operations like Where/Data.
type StoreProtocolPrice struct {
	g.Meta        `orm:"table:shop_store_protocol_price, do:true"`
	Id            interface{} // 协议编号
	StoreId       interface{} // 供应商编号
	BuyerStoreId  interface{} // 采购商编号
	ItemId        interface{} // 商品SKU编号
	ProductId     interface{} // 商品S编号
	UnitId        interface{} // 单位标识
	ProtocolPrice interface{} // 协议价
	CreatedAt     *gtime.Time //
	UpdatedAt     *gtime.Time //
}

type StoreProtocolPriceListInput struct {
	ml.BaseList
	Where StoreProtocolPrice // 查询条件
}

type StoreProtocolPriceListOutput struct {
	Items   []*entity.StoreProtocolPrice // 列表
	Page    int                          // 分页号码
	Total   int                          // 总页数
	Records int                          // 数据总数
	Size    int                          // 单页数量
}
