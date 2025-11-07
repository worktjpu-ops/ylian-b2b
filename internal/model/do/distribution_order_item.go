package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"yinglianai.com/internal/model/entity"
	"yinglianai.com/utility/core/ml"
)

// DistributionOrderItem is the golang structure of table trade_distribution_order_item for DAO operations like Where/Data.
type DistributionOrderItem struct {
	g.Meta                    `orm:"table:trade_distribution_order_item, do:true"`
	UoiId                     interface{} // 订单收益编号
	UserId                    interface{} // 用户编号
	OrderId                   interface{} // 订单编号
	ProductId                 interface{} // 商品编号
	ItemId                    interface{} // 商品SKU
	UoiBuyCommission          interface{} // 推广员佣金
	UoiDirectsellerCommission interface{} // 销售员佣金
	UoiDistributorCommission  interface{} // 分销商收益-本店销售获取差价
	BuyerUserId               interface{} // 买家编号
	UoiLevel                  interface{} // 等级
	UoiTime                   interface{} // 时间
	UoiActive                 interface{} // 是否有效(BOOL):0-未生效;1-有效
	StoreId                   interface{} // 店铺编号
	UoiIsPaid                 interface{} // 是否有效(BOOL):0-未支付;1-已支付
	UoiReceivetime            interface{} // 收货时间
}

type DistributionOrderItemListInput struct {
	ml.BaseList
	Where DistributionOrderItem // 查询条件
}

type DistributionOrderItemListOutput struct {
	Items   []*entity.DistributionOrderItem // 列表
	Page    int                             // 分页号码
	Total   int                             // 总页数
	Records int                             // 数据总数
	Size    int                             // 单页数量
}

type DistributionOrderItemListKeyOutput struct {
	Items   []interface{} // 列表
	Page    int           // 分页号码
	Total   int           // 总页数
	Records int           // 数据总数
	Size    int           // 单页数量
}
