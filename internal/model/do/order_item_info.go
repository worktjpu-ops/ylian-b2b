// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"yinglianai.com/internal/model/entity"
	"yinglianai.com/utility/core/ml"
)

// OrderItemInfo is the golang structure of table trade_order_item_info for DAO operations like Where/Data.
type OrderItemInfo struct {
	g.Meta      `orm:"table:trade_order_item_info, do:true"`
	OrderItemId interface{} // 会员价编号
	SkuSpec     interface{} // 商品规格
	ItemUnit    interface{} // 商品单位
	UnitName    interface{} // 单位名称
}

type OrderItemInfoListInput struct {
	ml.BaseList
	Where OrderItemInfo // 查询条件
}

type OrderItemInfoListOutput struct {
	Items   []*entity.OrderItemInfo // 列表
	Page    int                     // 分页号码
	Total   int                     // 总页数
	Records int                     // 数据总数
	Size    int                     // 单页数量
}
