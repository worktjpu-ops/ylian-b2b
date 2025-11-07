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

// ConsumeRecord is the golang structure of table pay_consume_record for DAO operations like Where/Data.
type ConsumeRecord struct {
	g.Meta                          `orm:"table:pay_consume_record, do:true"`
	ConsumeRecordId                 interface{} // 支付流水号
	OrderId                         interface{} // 商户订单编号
	UserId                          interface{} // 所属用编号
	UserNickname                    interface{} // 昵称
	CurrencyId                      interface{} // 货币编号
	CurrencySymbolLeft              interface{} // 左符号
	RecordTotal                     interface{} // 金额
	RecordMoney                     interface{} // 金额:record_total-佣金
	RecordCommissionFee             interface{} // 佣金:平台佣金针对销售收款
	RecordDistributionCommissionFee interface{} // 分销佣金:针对销售收款
	RecordDate                      *gtime.Time // 年-月-日
	RecordYear                      interface{} // 年
	RecordMonth                     interface{} // 月
	RecordDay                       interface{} // 日
	RecordTitle                     interface{} // 标题
	RecordDesc                      interface{} // 描述
	RecordTime                      interface{} // 支付时间
	TradeTypeId                     interface{} // 交易类型(ENUM):1201-购物; 1202-转账; 1203-充值; 1204-提现; 1205-销售; 1206-佣金; 1207-退货付款;1208-退货收款;1209-转账收款
	PaymentTypeId                   interface{} // 支付方式(ENUM):1301-货到付款; 1302-在线支付; 1303-白条支付; 1304-现金支付; 1305-线下支付;
	PaymentChannelId                interface{} // 支付渠道
	StoreId                         interface{} // 所属店铺
	ChainId                         interface{} // 所属门店
	PaymentMetId                    interface{} // 消费类型(ENUM):1-余额支付; 2-充值卡支付; 3-积分支付; 4-信用支付; 5-红包支付
	RecordEnable                    interface{} // 状态(BOOL):1-已收款;0-作废
	SubsiteId                       interface{} // 所属分站:0-总站
	Version                         interface{} // 版本
	FundAccountId                   interface{} // 账户 id
	BeforeBalance                   interface{} // 更新前可用余额
	AfterBalance                    interface{} // 更新后可用余额
	BeforeFrozenBalance             interface{} // 更新前冻结余额
	AfterFrozenBalance              interface{} // 更新后冻结余额
}

type ConsumeRecordListInput struct {
	ml.BaseList
	Where ConsumeRecord // 查询条件
}

type ConsumeRecordListOutput = ml.Pagination[*entity.ConsumeRecord]

type ConsumeRecordListKeyOutput struct {
	Items   []interface{} // 列表
	Page    int           // 分页号码
	Total   int           // 总页数
	Records int           // 数据总数
	Size    int           // 单页数量
}
