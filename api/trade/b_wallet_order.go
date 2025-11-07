package trade

import (
	"github.com/gogf/gf/v2/frame/g"
	"yinglianai.com/internal/model"
	"yinglianai.com/internal/model/entity"
)

// ---------------------------------------------------------------------------------------------------------------------
// 充值提现记录列表
// ---------------------------------------------------------------------------------------------------------------------

type BuyerWalletOrderListReq struct {
	g.Meta `path:"/trade/wallet/order/list" tags:"余额：充值、提现订单" method:"get" summary:"充值提现记录列表" auth:"res:BuyerOrder:r"`

	model.PaginationInput
	Sort string `json:"sort"  d:"desc"               v:"in:desc,asc" dc:"排序条件" `
	Sidx string `json:"sidx"  d:"created_at"         v:"required|in:created_at"            dc:"排序字段" `
	model.TimeRange
	Search         string   `json:"search"         v:"y_search"` // 搜索标题
	OrderId        []string `json:"order_id"                   ` // 充值、提现的订单编号
	TradeTypeId    []uint   `json:"trade_type_id"             `  // 1203-充值; 1204-提现;
	WithdrawState  []uint   `json:"withdraw_state"`              // 提现状态(ENUM):10-申请中;20-提现通过;30-驳回;40-打款完成
	RechargeIsPaid []uint   `json:"recharge_is_paid"`            // 付款状态(ENUM):3010-未付款;3013-已付款
}

type BuyerWalletOrderListRes model.WalletOrderListOutput

// ---------------------------------------------------------------------------------------------------------------------
// 充值提现记录详情
// ---------------------------------------------------------------------------------------------------------------------

type BuyerWalletOrderDetailReq struct {
	g.Meta `path:"/trade/wallet/order/detail" tags:"余额：充值、提现订单" method:"get" summary:"充值提现记录详情" auth:"res:BuyerOrder:r"`

	OrderId string `json:"order_id" v:"required#请输入提现、充值订单编号"   dc:"提现、充值订单编号编号"`
}

type BuyerWalletOrderDetailRes entity.WalletOrder
