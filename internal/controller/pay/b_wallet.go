package pay

import (
	"context"

	"yinglianai.com/api/pay"
	"yinglianai.com/internal/model"
	"yinglianai.com/internal/service"
)

var (
	BuyerWallet = cBuyerWallet{}
)

type cBuyerWallet struct{}

// ListLevel 定额充值列表
func (c *cBuyerWallet) ListLevel(ctx context.Context, _ *pay.BuyerWalletRechargeLevelListReq,
) (res *pay.BuyerWalletRechargeLevelListRes, err error) {
	result, err := service.Wallet().ListRechargeLevel(ctx, nil)
	if err != nil {
		return nil, err
	}
	res = (*pay.BuyerWalletRechargeLevelListRes)(result)
	return res, nil
}

// Recharge 充值
func (c *cBuyerWallet) Recharge(ctx context.Context, req *pay.BuyerWalletRechargeReq,
) (res *pay.BuyerWalletRechargeRes, err error) {
	order, err := service.Wallet().Create(ctx, req.RechargeId)
	if err != nil {
		return nil, err
	}
	res = (*pay.BuyerWalletRechargeRes)(order)
	return res, nil
}

// Withdraw 提现
func (c *cBuyerWallet) Withdraw(ctx context.Context, in *pay.BuyerWalletWithdrawReq) (res *pay.BuyerWalletWithdrawRes, err error) {
	_, err = service.Wallet().Withdraw(ctx, &model.WalletWithdrawInput{
		StoreId: service.BizCtx().GetStoreId(ctx),
		UserId:  service.BizCtx().GetUserId(ctx),
		Amount:  in.Amount,
	})
	return nil, err
}

// Balance 余额
func (c *cBuyerWallet) Balance(ctx context.Context, _ *pay.BuyerWalletBalanceReq) (res *pay.BuyerWalletBalanceRes, err error) {
	balance, err := service.Wallet().GetBalance(ctx, service.BizCtx().GetStoreId(ctx))
	if err != nil {
		return nil, err
	}
	res = (*pay.BuyerWalletBalanceRes)(balance)
	return
}
