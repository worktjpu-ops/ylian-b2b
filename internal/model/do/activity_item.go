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

// ActivityItem is the golang structure of table marketing_activity_item for DAO operations like Where/Data.
type ActivityItem struct {
	g.Meta       `orm:"table:marketing_activity_item, do:true"`
	ActItemId    interface{} // 商品表编号
	StoreId      interface{} // 发放人店铺编号
	UserId       interface{} // 发放人
	ProductId    interface{} // 产品编号
	ItemId       interface{} // 商品编号
	ActId        interface{} // 权益卡编号
	ActTypeId    interface{} // 活动类型编号
	ActTypeKey   interface{} // 权益子类型：SetPrice 指定价格；Discount 打折；Reduce 减价
	ActTypeValue interface{} // 权益子类型值
	CreatedAt    *gtime.Time //
	UpdatedAt    *gtime.Time //
}

type ActivityItemListInput struct {
	ml.BaseList
	Where ActivityItem // 查询条件
}

type ActivityItemListOutput struct {
	Items   []*entity.ActivityItem // 列表
	Page    int                    // 分页号码
	Total   int                    // 总页数
	Records int                    // 数据总数
	Size    int                    // 单页数量
}
