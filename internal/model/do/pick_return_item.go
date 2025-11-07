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

// PickReturnItem is the golang structure of table trade_pick_return_item for DAO operations like Where/Data.
type PickReturnItem struct {
	g.Meta          `orm:"table:trade_pick_return_item, do:true"`
	Id              interface{} // 出库退单详情编号
	PickReturnId    interface{} // 出库退单编号
	StockBillId     interface{} // 出库单编号
	OrderId         interface{} // 订单编号
	StoreId         interface{} // 店铺编号
	StockBillItemId interface{} //
	ProductId       interface{} // 产品编号
	ItemId          interface{} // 货品编号
	UnitId          interface{} // 单位编号
	ItemName        interface{} // 商品名称
	Quantity        interface{} // 商品数量
	Price           interface{} // 单价
	Remark          interface{} //
	CreatedAt       *gtime.Time //
	UpdatedAt       *gtime.Time //
}

type PickReturnItemListInput struct {
	ml.BaseList
	Where PickReturnItem // 查询条件
}

type PickReturnItemListOutput struct {
	Items   []*entity.PickReturnItem // 列表
	Page    int                      // 分页号码
	Total   int                      // 总页数
	Records int                      // 数据总数
	Size    int                      // 单页数量
}
