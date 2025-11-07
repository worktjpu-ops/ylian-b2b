package pay

import (
	"github.com/gogf/gf/v2/frame/g"
	"yinglianai.com/internal/model"
)

type BuyerRecordListReq struct {
	g.Meta `path:"/pay/consumeRecord/list" tags:"账单明细" method:"get" summary:"交易明细表-账户收支明细-资金流水表-账户金额变化流水分页查询" auth:"res:BuyerOrder:r"`

	model.PaginationInput
	RecordType string `json:"record_type" d:"all" v:"required|in:all,cash_out,credit,credit_repay,credit_pay,income,refund_gathering,balance,balance_deposit,balance_withdraw#请输入查询方式" dc:"全部账单-all; 现款支出-cash_out; 还款/赊账-credit; 还款-credit_repay; 赊账-credit_pay; 收入-income; 退款-refund_gathering; 充值/提现-balance; 充值-balance_deposit; 提现-balance_withdraw;"`
	Search     string `json:"search" `
	//RecordType string `json:"record_type" d:"balance" v:"required|in:balance,credit,all#请输入查询方式" dc:"余额:balance 赊账：credit 全部账单：all"`
	//Scope      string `json:"scope" d:"all" v:"required|in:all,in,out#请输入查询方式" dc:"全部:all 收入：in 支出：out"`

	//公共筛选条件
	//PaymentTypeId    uint `json:"payment_type_id" d:"0" v:"required|in:0,1301,1302,1303,1304,1305#请输入查询方式" dc:"0-全部; 支付方式(ENUM):1301-货到付款; 1302-在线支付; 1303-白条支付; 1304-现金支付; 1305-线下支付;"`
	//TradeTypeId      uint `json:"trade_type_id" d:"0" v:"required|in:0,1201,1202,1203,1204,1205,1206,1207,1208,1209#请输入查询方式" dc:"0-全部; 交易类型(ENUM):1201-购物; 1202-转账; 1203-充值; 1204-提现; 1205-销售; 1206-佣金; 1207-退货付款;1208-退货收款;1209-转账收款"`
	//PaymentChannelId uint `json:"payment_channel_id" d:"0" v:"required|in:0,1403,1401,1404,1422,1406,1413,1418#请输入查询方式" dc:"0-全部; 1403-微信支付; 1401-支付宝支付; 1404-白条支付; 1422-线下支付; 1406-余额支付; 1413-积分支付; 1418-银行app支付;"`
}

type BuyerRecordListRes model.BuyerConsumeRecordListOutput
