package service

import (
	"context"

	"github.com/shopspring/decimal"
	"yinglianai.com/internal/model"
	"yinglianai.com/internal/model/do"
	"yinglianai.com/internal/model/entity"
	"yinglianai.com/utility/yeepay"
)

type (
	IConsumeDeposit interface {
		// Find 查询数据
		Find(ctx context.Context, in *do.ConsumeDepositListInput) (out []*entity.ConsumeDeposit, err error)
		// List 分页读取
		List(ctx context.Context, in *do.ConsumeDepositListInput) (out *do.ConsumeDepositListOutput, err error)
		// Add 新增
		Add(ctx context.Context, in *do.ConsumeDeposit) (lastInsertId int64, err error)
		// Edit 编辑
		Edit(ctx context.Context, in *do.ConsumeDeposit) (affected int64, err error)
		// Remove 删除多条记录模式
		Remove(ctx context.Context, id any) (affected int64, err error)
		// ProcessDeposit 新增
		ProcessDeposit(ctx context.Context, in *model.ConsumeDepositInput) (lastInsertId int64, err error)
		// GetTradeNo 获取交易编号
		GetTradeNo(ctx context.Context, orderIdList []string) (tradeNo string, err error)
		// GetOrderId 根据交易编号 获取 订单编号
		GetOrderId(ctx context.Context, tradeNo string) (orderIds string, err error)
		// WechatApplet 微信小程序
		WechatApplet(ctx context.Context, in *do.ConsumeDeposit) (lastInsertId int64, err error)
		// WechatApp App
		WechatApp(ctx context.Context, in *do.ConsumeDeposit) (lastInsertId int64, err error)
		// WechatJSAPI 微信JSAPI
		WechatJSAPI(ctx context.Context, in *do.ConsumeDeposit) (lastInsertId int64, err error)
		// OfflinePay 离线支付
		OfflinePay(ctx context.Context, in *do.ConsumeDeposit) (lastInsertId int64, err error)
		// GetPayResult 获取业务返回数据
		GetPayResult(ctx context.Context, in *model.PaymentInput) (*model.PaymentOutput, error)
	}
	IConsumeTrade interface {
		// Find 查询数据
		Find(ctx context.Context, in *model.ConsumeTradeListInput) (out []*entity.ConsumeTrade, err error)
		// List 分页读取
		List(ctx context.Context, in *model.ConsumeTradeListInput) (out *model.ConsumeTradeListOutput, err error)
		// Add 新增
		Add(ctx context.Context, in *do.ConsumeTrade) (lastInsertId int64, err error)
		// Edit 编辑
		Edit(ctx context.Context, in *do.ConsumeTrade) (affected int64, err error)
		// Remove 删除多条记录模式
		Remove(ctx context.Context, id any) (affected int64, err error)
		MoneyPay(ctx context.Context, ids string, deposit *model.PayMetVo) (out *model.ProcessPayOutput, err error)
		CreditPay(ctx context.Context, ids string, deposit model.PayMetVo) (out *model.ProcessPayOutput, err error)
		DeliveryPay(ctx context.Context, ids string, deposit model.PayMetVo) (out *model.ProcessPayOutput, err error)
		ApplyDiscount(trade *entity.ConsumeTrade, paymentType uint, platformCommissionRate float64, mapPayActivity map[uint]*entity.StorePayActivity)

		OffLinePay(ctx context.Context, ids string, deposit model.PayMetVo) (out *model.ProcessPayOutput, err error)
		// OffLineBankPay 供应商线下银行支付
		OffLineBankPay(ctx context.Context, in *model.SellerPayMetVo) (out *model.ProcessPayOutput, err error)
		// OffLineCashPay 供应商线下现金支付
		OffLineCashPay(ctx context.Context, in *model.SellerPayMetVo) (out *model.ProcessPayOutput, err error)
	}

	IPaymentYop interface {
		// GetClient 初始化易宝客户端并做配置
		GetClient(ctx context.Context) (client *yeepay.Client, err error)
		AggPayTutelage(ctx context.Context, bm map[string]any) (*model.AggPayTutelageOutput, error)
		BankTransferPay(ctx context.Context, bm map[string]any) (*model.BankTransferPayOutput, error)
		OpenAccountBook(ctx context.Context, accountNo string) (string, error)
		AccountBookPayOrder(ctx context.Context, bm map[string]any) (string, error)
		UploadFileFromUrl(ctx context.Context, u string) (string, error)
		CreateProfitSharingOrder(ctx context.Context, in *model.ApplyTradeDivideInput) error
		ApplyTradeDivide(ctx context.Context, in *model.ApplyTradeDivideInput) error
		QueryAccountBook(ctx context.Context, id string) (out *model.YopAccountBookOutput, err error)
		QueryAccountInfo(ctx context.Context, merchantNo string) (out *model.YopAccountInfoOutput, err error)
		RefundBalance(ctx context.Context, in *model.YopRefundBalanceInput) (out *model.YopRefundBalanceOutput, err error)
		RefundOrder(ctx context.Context, in *model.YopRefundOrderInput) (out *model.YopRefundOrderOutput, err error)
		QueryAccountBalance(ctx context.Context, merchantNo string) (out float64, err error)
		AccountPayOrder(ctx context.Context, in *model.YopAccountPayOrderInput) (out *model.YopAccountPayOrderOutput, err error)
		ListMerchant(ctx context.Context, in *model.YopListMerchantInput) (out *model.YopListMerchantOutput, err error)
		CreateMerchant(ctx context.Context, in *model.YopCreateMerchantInput) (merId int64, err error)
		EditMerchant(ctx context.Context, in *model.YopEditMerchantInput) (affected int64, err error)
		GetMerchant(ctx context.Context, in *model.YopDetailMerchantInput) (out *model.YopDetailMerchantOutput, err error)
		SubmitAudit(ctx context.Context, in *model.YopSubmitAuditMerchantInput) (err error)
		FetchStatus(ctx context.Context, in *model.YopFetchStatusMerchantInput) (err error)
		RegisterNotify(ctx context.Context, in *model.YopRegisterNotifyInput) (err error)
	}
	IUserPointsHistory interface {
		// Find 查询数据
		Find(ctx context.Context, in *do.UserPointsHistoryListInput) (out []*entity.UserPointsHistory, err error)
		// List 分页读取
		List(ctx context.Context, in *do.UserPointsHistoryListInput) (out *do.UserPointsHistoryListOutput, err error)
		// Add 新增
		Add(ctx context.Context, in *do.UserPointsHistory) (lastInsertId int64, err error)
		// Edit 编辑
		Edit(ctx context.Context, in *do.UserPointsHistory) (affected int64, err error)
		// Remove 删除多条记录模式
		Remove(ctx context.Context, id any) (affected int64, err error)
	}
	IConsumeRecord interface {
		// Find 查询数据
		Find(ctx context.Context, in *do.ConsumeRecordListInput) (out []*entity.ConsumeRecord, err error)
		// List 分页读取
		List(ctx context.Context, in *do.ConsumeRecordListInput) (out *do.ConsumeRecordListOutput, err error)
		// Add 新增
		Add(ctx context.Context, in *do.ConsumeRecord) (lastInsertId int64, err error)
		// Edit 编辑
		Edit(ctx context.Context, in *do.ConsumeRecord) (affected int64, err error)
		// Remove 删除多条记录模式
		Remove(ctx context.Context, id any) (affected int64, err error)
		RecordList(ctx context.Context, in *model.SellerConsumeRecordListInput) (out *model.SellerConsumeRecordListOutput, err error)
		// RecordListForBuyer 采购商交易记录手机版
		RecordListForBuyer(ctx context.Context, in *model.BuyerConsumeRecordListInput) (out *model.BuyerConsumeRecordListOutput, err error)
		// RecordListForSellerPC 供应商交易记录PC版
		RecordListForSellerPC(ctx context.Context, in *model.SellerConsumeRecordPCListInput) (out *model.SellerConsumeRecordPCListOutput, err error)
		// AccountListForSellerPC 供应商资金对账（账号总览）PC版
		AccountListForSellerPC(ctx context.Context, in *model.SellerAccountListPCInput) (out *model.SellerAccountListPCOutput, err error)
		// AccountDetailForSellerPC 供应商资金对账（账号总览的详情）PC版
		AccountDetailForSellerPC(ctx context.Context, in *model.SellerAccountDetailPCInput) (out *model.SellerAccountDetailPCOutput, err error)
		// AccountRecordListForSellerPC 供应商资金对账 列表（明细）PC版
		AccountRecordListForSellerPC(ctx context.Context, in *model.SellerAccountRecordListPCInput) (out *model.SellerStatementRecordPCListOutput, err error)
		// AccountRecordDetailForSellerPC 供应商资金对账（明细）PC版
		AccountRecordDetailForSellerPC(ctx context.Context, in *model.SellerAccountRecordDetailPCInput) (out *model.SellerStatementRecordDetailPCOutput, err error)
	}
	IConsumeReturn interface {
		// DoRefund 执行退款操作
		DoRefund(ctx context.Context, orderReturns []*entity.OrderReturn) bool
		// SetReturnPaidYes 修改为退款已支付状态
		SetReturnPaidYes(ctx context.Context, returnIds []string) (bool, error)
		// DoRefundOrder 操作退款数据
		DoRefundOrder(ctx context.Context, orderRefundFlag bool, userId, storeId uint, userResource *entity.UserResource, orderId string, buyerUserMoney, buyerUserPoints decimal.Decimal, returnId string) (bool, error)
		// doOnLineRefund 执行线上支付退款
		DoOnlineRefund(ctx context.Context, returnId string) error
	}
	IUserPay interface {
		// Get 读取信息
		Get(ctx context.Context, id any) (out *entity.UserPay, err error)
		// Gets 读取多条信息
		Gets(ctx context.Context, id any) (list []*entity.UserPay, err error)
		// Find 查询数据
		Find(ctx context.Context, in *do.UserPayListInput) (out []*entity.UserPay, err error)
		// List 分页读取
		List(ctx context.Context, in *do.UserPayListInput) (out *do.UserPayListOutput, err error)
		// Add 新增
		Add(ctx context.Context, in *do.UserPay) (lastInsertId int64, err error)
		// Edit 编辑
		Edit(ctx context.Context, in *do.UserPay) (affected int64, err error)
		// Remove 删除多条记录模式
		Remove(ctx context.Context, id any) (affected int64, err error)
		// GetPayPasswd 获取支付密码
		GetPayPasswd(ctx context.Context, userId uint) (*entity.UserPay, error)
		// ChangePayPassword 修改支付密码
		ChangePayPassword(ctx context.Context, oldPayPassword, newPayPassword, payPassword string, userId uint) (bool, error)
	}
	IStorePay interface {
		// Get 读取信息
		Get(ctx context.Context, id any) (out *entity.StorePay, err error)
		// Gets 读取多条信息
		Gets(ctx context.Context, id any) (list []*entity.StorePay, err error)
		// Find 查询数据
		Find(ctx context.Context, in *model.StorePayListInput) (out []*entity.StorePay, err error)
		// List 分页读取
		List(ctx context.Context, in *model.StorePayListInput) (out *model.StorePayListOutput, err error)
		// Add 新增
		Add(ctx context.Context, in *do.StorePay) (lastInsertId int64, err error)
		// Edit 编辑
		Edit(ctx context.Context, in *do.StorePay) (affected int64, err error)
		// Remove 删除多条记录模式
		Remove(ctx context.Context, id any) (affected int64, err error)
		// GetPayPasswd 获取支付密码
		GetPayPasswd(ctx context.Context, storeId uint) (*entity.StorePay, error)
		// ChangePayPassword 修改支付密码
		ChangePayPassword(ctx context.Context, oldPayPassword, newPayPassword, payPassword string, storeId uint) (bool, error)
		// AddPayPassword 设置支付密码
		AddPayPassword(ctx context.Context, newPayPassword, payPassword string, storeId uint) error
	}
	IUserResource interface {
		// Get 读取信息
		Get(ctx context.Context, id any) (out *entity.UserResource, err error)
		// Gets 读取多条信息
		Gets(ctx context.Context, id any) (list []*entity.UserResource, err error)
		// Find 查询数据
		Find(ctx context.Context, in *do.UserResourceListInput) (out []*entity.UserResource, err error)
		// List 分页读取
		List(ctx context.Context, in *do.UserResourceListInput) (out *do.UserResourceListOutput, err error)
		// Add 新增
		Add(ctx context.Context, in *do.UserResource) (lastInsertId int64, err error)
		// Edit 编辑
		Edit(ctx context.Context, in *do.UserResource) (affected int64, err error)
		// Remove 删除多条记录模式
		Remove(ctx context.Context, id any) (affected int64, err error)
		// InitUserPoints 初始化用户积分
		InitUserPoints(ctx context.Context, userId uint) error
		// InitUserExperience 初始化用户经验等级
		InitUserExperience(ctx context.Context, userId uint) error
		// Experience 操作用户经验
		Experience(ctx context.Context, experienceVo *model.ExperienceVo) error
		// Points 积分操作
		Points(ctx context.Context, vo *model.UserPointsVo) (flag bool, err error)
		// 获取签到基本信息
		GetSignInfo(ctx context.Context, userId uint) (res *model.SignInfoOutput, err error)
		// 签到
		SignIn(ctx context.Context, userId uint) (flag bool, err error)
		// GetSignState 当天是否签到
		GetSignState(ctx context.Context, userId uint) (flag bool, err error)
	}

	IStoreResource interface {
		// Get 读取信息
		Get(ctx context.Context, id any) (out *entity.StoreResource, err error)
		// Gets 读取多条信息
		Gets(ctx context.Context, id any) (list []*entity.StoreResource, err error)
		// Find 查询数据
		Find(ctx context.Context, in *model.StoreResourceListInput) (out []*entity.StoreResource, err error)
		// List 分页读取
		List(ctx context.Context, in *model.StoreResourceListInput) (out *model.StoreResourceListOutput, err error)
		// Add 新增
		Add(ctx context.Context, in *do.StoreResource) (lastInsertId int64, err error)
		// Edit 编辑
		Edit(ctx context.Context, in *do.StoreResource) (affected int64, err error)
		// Remove 删除多条记录模式
		Remove(ctx context.Context, id any) (affected int64, err error)
		// InitStorePoints 初始化店铺积分余额
		InitStorePoints(ctx context.Context, storeId uint) error
		GetYopAccountBookNo(ctx context.Context, storeId uint) (string, error)
	}
	IWallet interface {
		Get(ctx context.Context, id any) (out *entity.RechargeLevel, err error)
		Create(ctx context.Context, id any) (out *model.WalletRechargeCreateOutput, err error)
		ListRechargeLevel(ctx context.Context, in *model.WalletRechargeLevelListInput) (out *model.WalletRechargeLevelListOutput, err error)
		GetBalance(ctx context.Context, id uint) (out *model.WalletBalanceOutput, err error)
		Withdraw(ctx context.Context, in *model.WalletWithdrawInput) (out *model.WalletWithdrawOutput, err error)
		WithdrawRefundNotify(ctx context.Context, in *model.WalletWithdrawRefundNotifyInput) error
	}
	IStoreBank interface {
		List(ctx context.Context, in *model.StoreBankListInput) (out *model.StoreBankListOutput, err error)
		Create(ctx context.Context, in *model.StoreBankCreateInput) (out *model.StoreBankCreateOutput, err error)
		EditState(ctx context.Context, in *model.StoreBankEditInput) (err error)
		Remove(ctx context.Context, in *model.StoreBankRemoveInput) (err error)
		InitOnline(ctx context.Context, in *model.StoreBankInitOnlineInput) (err error)
		InitOffline(ctx context.Context, in *model.StoreBankInitOfflineInput) (err error)
		InitOnlineBalance(ctx context.Context, in *model.StoreBankInitOfflineBalanceInput) (err error)
	}
	IConsumeWithdraw interface {
		List(ctx context.Context, in *model.ConsumeWithdrawListInput) (out *model.ConsumeWithdrawListOutput, err error)
		Create(ctx context.Context, in *model.ConsumeWithdrawCreateInput) (out *model.ConsumeWithdrawCreateOutput, err error)
		Audit(ctx context.Context, in *model.ConsumeWithdrawAuditInput) (err error)
		ResultNotify(ctx context.Context, in *model.ConsumeWithdrawResultNotifyInput) error
	}
)

var (
	localConsumeReturn     IConsumeReturn
	localUserPay           IUserPay
	localStorePay          IStorePay
	localUserResource      IUserResource
	localStoreResource     IStoreResource
	localConsumeRecord     IConsumeRecord
	localConsumeTrade      IConsumeTrade
	localPaymentYop        IPaymentYop
	localUserPointsHistory IUserPointsHistory
	localConsumeDeposit    IConsumeDeposit
	localWallet            IWallet
	localStoreBank         IStoreBank
	localConsumeWithdraw   IConsumeWithdraw
)

func ConsumeRecord() IConsumeRecord {
	if localConsumeRecord == nil {
		panic("implement not found for interface IConsumeRecord, forgot register?")
	}
	return localConsumeRecord
}

func RegisterConsumeRecord(i IConsumeRecord) {
	localConsumeRecord = i
}

func ConsumeReturn() IConsumeReturn {
	if localConsumeReturn == nil {
		panic("implement not found for interface IConsumeReturn, forgot register?")
	}
	return localConsumeReturn
}

func RegisterConsumeReturn(i IConsumeReturn) {
	localConsumeReturn = i
}

func UserPay() IUserPay {
	if localUserPay == nil {
		panic("implement not found for interface IUserPay, forgot register?")
	}
	return localUserPay
}

func StorePay() IStorePay {
	if localStorePay == nil {
		panic("implement not found for interface IStorePay, forgot register?")
	}
	return localStorePay
}

func RegisterUserPay(i IUserPay) {
	localUserPay = i
}

func RegisterStorePay(i IStorePay) {
	localStorePay = i
}

func UserResource() IUserResource {
	if localUserResource == nil {
		panic("implement not found for interface IUserResource, forgot register?")
	}
	return localUserResource
}

func RegisterUserResource(i IUserResource) {
	localUserResource = i
}

func StoreResource() IStoreResource {
	if localStoreResource == nil {
		panic("implement not found for interface IStoreResource, forgot register?")
	}
	return localStoreResource
}

func RegisterStoreResource(i IStoreResource) {
	localStoreResource = i
}

func ConsumeDeposit() IConsumeDeposit {
	if localConsumeDeposit == nil {
		panic("implement not found for interface IConsumeDeposit, forgot register?")
	}
	return localConsumeDeposit
}

func RegisterConsumeDeposit(i IConsumeDeposit) {
	localConsumeDeposit = i
}

func ConsumeTrade() IConsumeTrade {
	if localConsumeTrade == nil {
		panic("implement not found for interface IConsumeTrade, forgot register?")
	}
	return localConsumeTrade
}

func RegisterConsumeTrade(i IConsumeTrade) {
	localConsumeTrade = i
}

func PaymentYop() IPaymentYop {
	if localPaymentYop == nil {
		panic("implement not found for interface IPaymentYop, forgot register?")
	}
	return localPaymentYop
}

func RegisterPaymentYop(i IPaymentYop) {
	localPaymentYop = i
}

func UserPointsHistory() IUserPointsHistory {
	if localUserPointsHistory == nil {
		panic("implement not found for interface IUserPointsHistory, forgot register?")
	}
	return localUserPointsHistory
}

func RegisterUserPointsHistory(i IUserPointsHistory) {
	localUserPointsHistory = i
}

func Wallet() IWallet {
	if localWallet == nil {
		panic("implement not found for interface IWallet, forgot register?")
	}
	return localWallet
}

func RegisterWallet(i IWallet) {
	localWallet = i
}

func StoreBank() IStoreBank {
	if localStoreBank == nil {
		panic("implement not found for interface IStoreBank, forgot register?")
	}
	return localStoreBank
}

func RegisterStoreBank(i IStoreBank) {
	localStoreBank = i
}

func ConsumeWithdraw() IConsumeWithdraw {
	if localConsumeWithdraw == nil {
		panic("implement not found for interface IConsumeWithdraw, forgot register?")
	}
	return localConsumeWithdraw
}

func RegisterConsumeWithdraw(i IConsumeWithdraw) {
	localConsumeWithdraw = i
}
