package entity

// DistributionCommission is the golang structure for table distribution_commission.
type DistributionCommission struct {
	UserId                             uint    `json:"user_id"                               ` // 店铺编号
	CommissionAmount                   float64 `json:"commission_amount"                     ` // 佣金总额:历史总额度
	CommissionDirectsellerAmount0      float64 `json:"commission_directseller_amount_0"      ` // 销售员佣金
	CommissionDirectsellerAmount1      float64 `json:"commission_directseller_amount_1"      ` // 二级销售员
	CommissionDirectsellerAmount2      float64 `json:"commission_directseller_amount_2"      ` // 三级销售员
	CommissionBuyAmount0               float64 `json:"commission_buy_amount_0"               ` // 推广消费佣金
	CommissionBuyAmount1               float64 `json:"commission_buy_amount_1"               ` // 消费佣金
	CommissionBuyAmount2               float64 `json:"commission_buy_amount_2"               ` // 消费佣金
	CommissionClickAmount0             float64 `json:"commission_click_amount_0"             ` // 本店流量佣金
	CommissionClickAmount1             float64 `json:"commission_click_amount_1"             ` // 一级流量佣金
	CommissionClickAmount2             float64 `json:"commission_click_amount_2"             ` // 二级流量佣金
	CommissionRegAmount0               float64 `json:"commission_reg_amount_0"               ` // 本店注册佣金
	CommissionRegAmount1               float64 `json:"commission_reg_amount_1"               ` // 一级注册佣金
	CommissionRegAmount2               float64 `json:"commission_reg_amount_2"               ` // 二级注册佣金
	CommissionSettled                  float64 `json:"commission_settled"                    ` // 已经结算佣金
	CommissionDirectsellerSettled      float64 `json:"commission_directseller_settled"       ` // 销售员已经结算
	CommissionBuySettled               float64 `json:"commission_buy_settled"                ` // 推广员已经结算
	CommissionBuyDa                    float64 `json:"commission_buy_da"                     ` // 区代理收益
	CommissionBuyCa                    float64 `json:"commission_buy_ca"                     ` // 市代理收益
	CommissionDirectsellerDa           float64 `json:"commission_directseller_da"            ` // 区代理收益
	CommissionDirectsellerCa           float64 `json:"commission_directseller_ca"            ` // 市代理收益
	CommissionBuyTrade0                float64 `json:"commission_buy_trade_0"                ` // 交易总额
	CommissionBuyTrade1                float64 `json:"commission_buy_trade_1"                ` // 交易总额
	CommissionBuyTrade2                float64 `json:"commission_buy_trade_2"                ` // 交易总额
	CommissionBuyDaTrade               float64 `json:"commission_buy_da_trade"               ` // 交易总额
	CommissionBuyCaTrade               float64 `json:"commission_buy_ca_trade"               ` // 交易总额
	CommissionDirectsellerTrade0       float64 `json:"commission_directseller_trade_0"       ` // 交易总额
	CommissionDirectsellerTrade1       float64 `json:"commission_directseller_trade_1"       ` // 交易总额
	CommissionDirectsellerTrade2       float64 `json:"commission_directseller_trade_2"       ` // 交易总额
	CommissionDirectsellerDaTrade      float64 `json:"commission_directseller_da_trade"      ` // 交易总额
	CommissionDirectsellerCaTrade      float64 `json:"commission_directseller_ca_trade"      ` // 交易总额
	CommissionPartnerBuyTrade          float64 `json:"commission_partner_buy_trade"          ` // 合伙人交易总额
	CommissionPartnerDirectsellerTrade float64 `json:"commission_partner_directseller_trade" ` // 合伙人交易总额
	CommissionPartnerDepositTrade      float64 `json:"commission_partner_deposit_trade"      ` // 合伙人充值总额
	CommissionDistributorAmount        float64 `json:"commission_distributor_amount"         ` // 分销商收益
	CommissionSalespersonAmount        float64 `json:"commission_salesperson_amount"         ` // 销售员收益
	CommissionRefundAmount             float64 `json:"commission_refund_amount"              ` // 退款总佣金
	Version                            uint    `json:"version"                               ` // 版本
}
