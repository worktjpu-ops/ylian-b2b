package pay

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
	"yinglianai.com/internal/model"
)

type RecordListReq struct {
	g.Meta `path:"/pay/consumeRecord/list" tags:"交易明细" method:"get" summary:"交易明细表-账户收支明细-资金流水表-账户金额变化流水分页查询" auth:"res:SellerOrder:r"`

	model.PaginationInput
	RecordType string `json:"record_type" d:"balance" v:"required|in:balance,pending_settlement#请输入查询方式" dc:"余额:balance 赊账：credit"`
}

type RecordListRes model.SellerConsumeRecordListOutput

// 供应商PC版的交易记录
type SellerRecordListForPCReq struct {
	g.Meta `path:"/pay/consumeRecordPC/list" tags:"交易明细" method:"get" summary:"交易明细表-账户收支明细-资金流水表-账户金额变化流水分页查询" auth:"res:SellerOrder:r"`

	model.PaginationInput
	RecordType string      `json:"record_type" d:"all" v:"required|in:all,balance,pending_settlement#请输入查询方式" dc:"全部：all 余额:balance 待结算：pending_settlement"`
	DealStatus uint        `json:"deal_status" d:"0" v:"required|in:0,1000,2000,3000,4000,5000#请输入查询方式" dc:"0:全部;  进行中:1000;  待结算：2000; 退款：3000; 交易成功：4000; 交易关闭：5000"`
	StartTime  *gtime.Time `json:"start_time" dc:"开始时间"`
	EndTime    *gtime.Time `json:"end_time" dc:"结束时间"`
	OrderId    string      `json:"order_id" dc:"订单编号，退款编号，支付流水编号"`
}

type SellerRecordListForPCRes model.SellerConsumeRecordPCListOutput

// 供应商PC版的资金对账
type SellerAccountListForPCReq struct {
	g.Meta `path:"/pay/statementOfAccount/accountList" tags:"资金对账" method:"get" summary:"资金对账-账户概览查询" auth:"res:SellerOrder:r"`

	model.PaginationInput
	Account   string      `json:"account" d:"all" v:"required|in:all,balance#请输入查询方式" dc:"全部账号：all 店铺余额账号:balance"`
	StartTime *gtime.Time `json:"start_time" dc:"开始时间"`
	EndTime   *gtime.Time `json:"end_time" dc:"结束时间"`
	TimeType  string      `json:"time_type" d:"day" v:"required|in:day,month,year,range#请输入查询方式" dc:"按日汇总-day; 按月汇总-month; 按年汇总-year; 按时间段汇总-range"`
}

type SellerAccountListForPCRes model.SellerAccountListPCOutput

type SellerAccountDetailForPCReq struct {
	g.Meta `path:"/pay/statementOfAccount/accountDetail" tags:"资金对账" method:"get" summary:"资金对账-账号概览详细查询" auth:"res:SellerOrder:r"`

	//model.PaginationInput 收入、支出类型当前极少，暂不做分页
	Account   string      `json:"account" d:"all" v:"required|in:all,balance#请输入查询方式" dc:"全部账号：all 店铺余额账号:balance"`
	StartTime *gtime.Time `json:"start_time" dc:"开始时间"`
	EndTime   *gtime.Time `json:"end_time" dc:"结束时间"`
}

type SellerAccountDetailForPCRes model.SellerAccountDetailPCOutput

type SellerAccountDownloadForPCReq struct {
	g.Meta `path:"/pay/statementOfAccount/accountDownload" tags:"资金对账" method:"get" summary:"资金对账-账户概览导出" auth:"res:SellerOrder:r"`

	Account   string      `json:"account" d:"all" v:"required|in:all,balance#请输入查询方式" dc:"全部账号：all 店铺余额账号:balance"`
	StartTime *gtime.Time `json:"start_time" dc:"开始时间"`
	EndTime   *gtime.Time `json:"end_time" dc:"结束时间"`
}

type SellerAccountDownloadForPCRes model.SellerAccountDownloadPCOutput

type SellerStatementRecordListForPCReq struct {
	g.Meta `path:"/pay/statementOfAccount/recordList" tags:"资金对账" method:"get" summary:"资金对账-对账单记录明细查询" auth:"res:SellerOrder:r"`

	model.PaginationInput
	Account        string      `json:"account" d:"all" v:"required|in:all,balance#请输入查询方式" dc:"全部账号：all 店铺余额账号:balance"`
	TradeType      uint        `json:"trade_type" d:"0" v:"required|in:0,1001,2001#请输入查询方式" dc:"全部-0; 实际订单销售收入:1001  订单手续费：2001"`
	PaymentTypeId  uint        `json:"payment_type_id"  dc:"1302-在线支付; 1303-白条支付; 1304-现金支付; 1305-线下支付;" `
	StartTime      *gtime.Time `json:"start_time" dc:"开始时间"`
	EndTime        *gtime.Time `json:"end_time" dc:"结束时间"`
	OrderId        string      `json:"order_id" dc:"订单编号，退款编号，支付流水编号"`
	BuyerStoreName string      `json:"buyer_store_name" dc:"往来对象"`
}

type SellerStatementRecordListForPCRes model.SellerStatementRecordPCListOutput

type SellerStatementRecordDetailForPCReq struct {
	g.Meta  `path:"/pay/statementOfAccount/recordDetail" tags:"资金对账" method:"get" summary:"资金对账-明细 查询" auth:"res:SellerOrder:r"`
	OrderId string `json:"order_id" dc:"订单编号，退款编号，支付流水编号"`
}

type SellerStatementRecordDetailForPCRes model.SellerStatementRecordDetailPCOutput

type SellerStatementRecordDownloadForPCReq struct {
	g.Meta `path:"/pay/statementOfAccount/recordDownload" tags:"资金对账" method:"get" summary:"资金对账-明细报表导出" auth:"res:SellerOrder:r"`

	Account       string      `json:"account" d:"all" v:"required|in:all,balance#请输入查询方式" dc:"全部账号：all 店铺余额账号:balance"`
	TradeType     uint        `json:"trade_type" d:"0" v:"required|in:0,1001,2001#请输入查询方式" dc:"全部-0; 实际订单销售收入:1001  订单手续费：2001"`
	PaymentTypeId uint        `json:"payment_type_id"  dc:"1301-货到付款; 1302-在线支付; 1303-白条支付; 1304-现金支付; 1305-线下支付;" ` // 支付方式(ENUM): 1301-货到付款; 1302-在线支付; 1303-白条支付; 1304-现金支付; 1305-线下支付;
	StartTime     *gtime.Time `json:"start_time" dc:"开始时间"`
	EndTime       *gtime.Time `json:"end_time" dc:"结束时间"`
	OrderId       string      `json:"order_id" dc:"订单编号，退款编号，支付流水编号"`
}

type SellerStatementRecordDownloadForPCRes model.SellerRecordDownloadPCOutput

type SellerStatementRecordRelatedForPCReq struct {
	g.Meta  `path:"/pay/statementOfAccount/recordRelated" tags:"资金对账" method:"get" summary:"资金对账-关联记录查询" auth:"res:SellerOrder:r"`
	OrderId string `json:"order_id" dc:"订单编号，退款编号，支付流水编号"`
}

type SellerStatementRecordRelatedForPCRes model.SellerConsumeRecordPCListOutput
