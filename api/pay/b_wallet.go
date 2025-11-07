package pay

import (
	"github.com/gogf/gf/v2/frame/g"
	"yinglianai.com/internal/model"
)

type BuyerWalletRechargeReq struct {
	g.Meta     `path:"/wallet/recharge" tags:"钱包" method:"post" summary:"创建充值订单" auth:"res:BuyerRecharge:c"`
	RechargeId int64 `json:"recharge_id" v:"required" dc:"充值卡 id"`
}

type BuyerWalletRechargeRes model.WalletRechargeCreateOutput

type BuyerWalletRechargeLevelListReq struct {
	g.Meta `path:"/wallet/recharge/level/" tags:"钱包" method:"get" summary:"充值金额列表" auth:"res:BuyerRecharge:r"`
}

type BuyerWalletRechargeLevelListRes model.WalletRechargeLevelListOutput

type BuyerWalletBalanceReq struct {
	g.Meta `path:"/wallet/balance" tags:"钱包" method:"get" summary:"钱包余额" auth:"res:BuyerRecharge:r"`
}

type BuyerWalletBalanceRes model.WalletBalanceOutput

type BuyerWalletWithdrawReq struct {
	g.Meta `path:"/wallet/withdraw" tags:"钱包" method:"post" summary:"提现" auth:"res:BuyerWithdraw:c"`
	Amount float64 `json:"amount" v:"required" dc:"提现金额"`
}

type BuyerWalletWithdrawRes model.WalletRechargeCreateOutput
