package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"yinglianai.com/internal/model/entity"
	"yinglianai.com/utility/core/ml"
)

// DistributionOrder is the golang structure of table trade_distribution_order for DAO operations like Where/Data.
type DistributionOrder struct {
	g.Meta                   `orm:"table:trade_distribution_order, do:true"`
	UoId                     interface{} // 订单收益编号
	UserId                   interface{} // 用户编号:上级ID,获取佣金推广员
	OrderId                  interface{} // 订单编号
	UoBuyCommission          interface{} // 推广员佣金
	UoDirectsellerCommission interface{} // 销售员佣金
	BuyerUserId              interface{} // 买家编号
	StoreId                  interface{} // 店铺编号
	UoLevel                  interface{} // 等级
	UoTime                   interface{} // 时间
	UoActive                 interface{} // 是否有效(BOOL):0-未生效;1-有效
	UoRemark                 interface{} // 备注
	UoIsPaid                 interface{} // 是否有效(BOOL):0-未支付;1-已支付
	UoPaytime                interface{} // 支付时间
	UoReceivetime            interface{} // 收货时间
}

type DistributionOrderListInput struct {
	ml.BaseList
	Where DistributionOrder // 查询条件
}

type DistributionOrderListOutput struct {
	Items   []*entity.DistributionOrder // 列表
	Page    int                         // 分页号码
	Total   int                         // 总页数
	Records int                         // 数据总数
	Size    int                         // 单页数量
}

type DistributionOrderListKeyOutput struct {
	Items   []interface{} // 列表
	Page    int           // 分页号码
	Total   int           // 总页数
	Records int           // 数据总数
	Size    int           // 单页数量
}
