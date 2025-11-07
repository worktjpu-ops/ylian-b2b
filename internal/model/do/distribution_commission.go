package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"yinglianai.com/internal/model/entity"
	"yinglianai.com/utility/core/ml"
)

// DistributionCommission is the golang structure of table pay_distribution_commission for DAO operations like Where/Data.
type DistributionCommission struct {
	g.Meta                             `orm:"table:pay_distribution_commission, do:true"`
	UserId                             interface{} // 店铺编号
	CommissionAmount                   interface{} // 佣金总额:历史总额度
	CommissionDirectsellerAmount0      interface{} // 销售员佣金
	CommissionDirectsellerAmount1      interface{} // 二级销售员
	CommissionDirectsellerAmount2      interface{} // 三级销售员
	CommissionBuyAmount0               interface{} // 推广消费佣金
	CommissionBuyAmount1               interface{} // 消费佣金
	CommissionBuyAmount2               interface{} // 消费佣金
	CommissionClickAmount0             interface{} // 本店流量佣金
	CommissionClickAmount1             interface{} // 一级流量佣金
	CommissionClickAmount2             interface{} // 二级流量佣金
	CommissionRegAmount0               interface{} // 本店注册佣金
	CommissionRegAmount1               interface{} // 一级注册佣金
	CommissionRegAmount2               interface{} // 二级注册佣金
	CommissionSettled                  interface{} // 已经结算佣金
	CommissionDirectsellerSettled      interface{} // 销售员已经结算
	CommissionBuySettled               interface{} // 推广员已经结算
	CommissionBuyDa                    interface{} // 区代理收益
	CommissionBuyCa                    interface{} // 市代理收益
	CommissionDirectsellerDa           interface{} // 区代理收益
	CommissionDirectsellerCa           interface{} // 市代理收益
	CommissionBuyTrade0                interface{} // 交易总额
	CommissionBuyTrade1                interface{} // 交易总额
	CommissionBuyTrade2                interface{} // 交易总额
	CommissionBuyDaTrade               interface{} // 交易总额
	CommissionBuyCaTrade               interface{} // 交易总额
	CommissionDirectsellerTrade0       interface{} // 交易总额
	CommissionDirectsellerTrade1       interface{} // 交易总额
	CommissionDirectsellerTrade2       interface{} // 交易总额
	CommissionDirectsellerDaTrade      interface{} // 交易总额
	CommissionDirectsellerCaTrade      interface{} // 交易总额
	CommissionPartnerBuyTrade          interface{} // 合伙人交易总额
	CommissionPartnerDirectsellerTrade interface{} // 合伙人交易总额
	CommissionPartnerDepositTrade      interface{} // 合伙人充值总额
	CommissionDistributorAmount        interface{} // 分销商收益
	CommissionSalespersonAmount        interface{} // 销售员收益
	CommissionRefundAmount             interface{} // 退款总佣金
	Version                            interface{} // 版本
}

type DistributionCommissionListInput struct {
	ml.BaseList
	Where DistributionCommission // 查询条件
}

type DistributionCommissionListOutput struct {
	Items   []*entity.DistributionCommission // 列表
	Page    int                              // 分页号码
	Total   int                              // 总页数
	Records int                              // 数据总数
	Size    int                              // 单页数量
}

type DistributionCommissionListKeyOutput struct {
	Items   []interface{} // 列表
	Page    int           // 分页号码
	Total   int           // 总页数
	Records int           // 数据总数
	Size    int           // 单页数量
}
