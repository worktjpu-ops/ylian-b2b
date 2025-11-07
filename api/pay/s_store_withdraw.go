package pay

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
	"yinglianai.com/internal/model"
	"yinglianai.com/utility/core/ml"
)

type SellerIndexWithdrawReq struct {
	g.Meta `path:"/pay/withdrawal" tags:"提现管理" method:"get" summary:"提现记录" auth:"res:SelleWithdraw:r"`
	ml.BaseList
	StartTime *gtime.Time `json:"start_time" dc:"开始日期" v:"date-format:Y-m-d H:i:s#时间格式错误" field:"request_time" where:"GE"`
	EndTime   *gtime.Time `json:"end_time"   dc:"结束日期" v:"date-format:Y-m-d H:i:s#时间格式错误" field:"request_time" where:"LE"`
	Search    string      `json:"search"         v:"y_search"` // 搜索
}

type SellerIndexWithdrawItem struct {
	WithdrawId        int64       `json:"withdraw_id"         orm:"withdraw_id"         ` // 编号
	UserId            uint        `json:"user_id"             orm:"user_id"             ` // 用户编号
	StoreId           uint        `json:"store_id"            orm:"store_id"            ` // 所属店铺
	OrderId           string      `json:"order_id"            orm:"order_id"            ` // 关联订单 id
	OtherRefundNo     string      `json:"other_refund_no"     orm:"other_refund_no"     ` // 关联退款单号
	RequestAmount     float64     `json:"request_amount"      orm:"request_amount"      ` // 申请金额
	ReceiveAmount     float64     `json:"receive_amount"      orm:"receive_amount"      ` // 到账金额
	FeeAmount         float64     `json:"fee_amount"          orm:"fee_amount"          ` // 手续费金额
	FeeRate           float64     `json:"fee_rate"            orm:"fee_rate"            ` // 手续费
	Mobile            string      `json:"mobile"              orm:"mobile"              ` // 联系手机
	BankName          string      `json:"bank_name"           orm:"bank_name"           ` // 银行名称
	CardName          string      `json:"card_name"           orm:"card_name"           ` // 开户名称
	CardCode          string      `json:"card_code"           orm:"card_code"           ` // 银行账户
	State             int         `json:"state"               orm:"state"               ` // 提现状态(ENUM):10 待审核 20 审核通过 30 审核拒绝 40 打款处理中 50 打款成功 60 打款失败 70 已取消
	Remark            string      `json:"remark"              orm:"remark"              ` // 用户备注
	RequestId         string      `json:"request_id"          orm:"request_id"          ` // 请求号
	RequestTime       *gtime.Time `json:"request_time"        orm:"request_time"        ` // 请求时间
	OperatorRemark    string      `json:"operator_remark"     orm:"operator_remark"     ` // 审核备注
	ChannelState      string      `json:"channel_state"       orm:"channel_state"       ` // 提现渠道状态
	ChannelFailReason string      `json:"channel_fail_reason" orm:"channel_fail_reason" ` // 提现渠道失败原因
}

type SellerIndexWithdrawRes ml.Pagination[*SellerIndexWithdrawItem]

type SellerStoreWithdrawReq struct {
	g.Meta        `path:"/pay/withdrawal" tags:"提现管理" method:"post" summary:"申请提现" auth:"res:SelleWithdraw:c"`
	RequestAmount float64 `json:"request_amount" v:"min:0.01|max:1000000#最低提现金额为 0.01|最大金额不能超过 1000000"`
	Remark        string  `json:"remark"`
	FundAccountId int64   `json:"fund_account_id" v:"required|min:1#银行账户不能为空"`
	CardName      string  `json:"card_name" v:"required|length:1,20#账户名称不能为空"`
	BankName      string  `json:"bank_name"  v:"required|length:1,50#开户银行不能为空"`
	CardCode      string  `json:"card_code"  v:"required|length:1,50#银行账户不能为空"`
	CardType      string  `json:"card_type" v:"required|in:DEBIT_CARD,CREDIT_CARD,QUASI_CREDIT_CARD,PASSBOOK,UNIT_SETTLE_CARD,PUBLIC_CARD#账户类型不能为空"`
}

type SellerStoreWithdrawRes model.ConsumeWithdrawCreateOutput

type SellerShowWithdrawReq struct {
	g.Meta     `path:"/pay/withdrawal/{withdraw_id}" tags:"提现管理" method:"get" summary:"获取提现详情" auth:"res:SelleWithdraw:r"`
	WithdrawId int64 `json:"withdraw_id" v:"required#银行账户ID不能为空" dc:"提现 ID"`
}

type SellerShowWithdrawRes struct {
}

type SellerDestroyWithdrawReq struct {
	g.Meta     `path:"/pay/withdrawal/{withdraw_id}" tags:"提现管理" method:"delete" summary:"删除店铺账户" auth:"res:SelleWithdraw:r"`
	WithdrawId int64 `json:"withdraw_id" v:"required#银行账户ID不能为空" dc:"提现 ID"`
}

type SellerDestroyWithdrawRes struct{}
