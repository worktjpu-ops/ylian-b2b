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

// PickReturn is the golang structure of table trade_pick_return for DAO operations like Where/Data.
type PickReturn struct {
	g.Meta         `orm:"table:trade_pick_return, do:true"`
	PickReturnId   interface{} // 出库退单编号
	State          interface{} // 审核状态：100 待审核，200 已审核，300 不通过
	ReceiveState   interface{} // 收货状态：100 未收货，200 部分收货，300 已收货
	PayState       interface{} // 退款状态：100 未退款，200 部分退款，300 已退款
	ReturnSubtotal interface{} // 退单金额
	StoreId        interface{} // 卖家店铺
	BuyerStoreId   interface{} // 买家店铺
	SellerId       interface{} // 卖家编号
	EmployeeId     interface{} // 业务员
	OrderId        interface{} // 订单编号
	StockBillId    interface{} // 出库单编号
	Address        interface{} // 地址
	Remark         interface{} // 备注
	CreatedAt      *gtime.Time //
	UpdatedAt      *gtime.Time //
}

type PickReturnListInput struct {
	ml.BaseList
	Where PickReturn // 查询条件
}

type PickReturnListOutput struct {
	Items   []*entity.PickReturn // 列表
	Page    int                  // 分页号码
	Total   int                  // 总页数
	Records int                  // 数据总数
	Size    int                  // 单页数量
}
