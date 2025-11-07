package pricing

import "github.com/shopspring/decimal"

// CalculateDiscount 计算折扣后价格，四舍五入
// discount 是一个折扣值 如 95
func CalculateDiscount(amount, discount decimal.Decimal) decimal.Decimal {
	if discount.GreaterThan(decimal.Zero) && discount.LessThan(decimal.NewFromInt(100)) {
		return amount.Mul(discount).Div(decimal.NewFromFloat(100)).Round(2)
	}
	return amount
}

// CalculateCommissionFee 计算佣金
// 用反向计算的方式来避免计算不均的问题，多的钱是给平台
// commissionFee 是一个费率值 如 0.006
func CalculateCommissionFee(amount, commissionFee decimal.Decimal) decimal.Decimal {
	return amount.Sub(amount.Mul(decimal.NewFromInt(1).Sub(commissionFee)).RoundBank(2))
}
