package pricing

import (
	"testing"

	"github.com/shopspring/decimal"
)

func TestCalculateDiscount(t *testing.T) {
	type args struct {
		amount   float64
		discount float64
	}
	tests := []struct {
		name string
		args args
		want decimal.Decimal
	}{
		{"zero", args{1, 0}, decimal.NewFromInt(1)},
		{"over", args{1, 100}, decimal.NewFromInt(1)},
		{"95", args{1, 95}, decimal.NewFromFloat(0.95)},
		{"3.45", args{3.45, 10}, decimal.NewFromFloat(0.35)},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := CalculateDiscount(decimal.NewFromFloat(tt.args.amount), decimal.NewFromFloat(tt.args.discount)); !tt.want.Equal(got) {
				t.Errorf("CalculateDiscount() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestCalculateCommissionFee(t *testing.T) {
	type args struct {
		amount        float64
		commissionFee decimal.Decimal
	}
	tests := []struct {
		name string
		args args
		want decimal.Decimal
	}{
		{"zero", args{1, decimal.Zero}, decimal.Zero},
		{"test1", args{1.6, decimal.NewFromInt(6).Div(decimal.NewFromInt(1000))}, decimal.NewFromFloat(0.01)},
		{"test2", args{3.45, decimal.NewFromInt(1).Div(decimal.NewFromInt(10))}, decimal.NewFromFloat(0.35)},
		{"yop", args{10.9, decimal.NewFromFloat(0.23).Div(decimal.NewFromInt(100))}, decimal.NewFromFloat(0.03)},
		{"yop y", args{10.9, decimal.NewFromFloat(0.6).Div(decimal.NewFromInt(100))}, decimal.NewFromFloat(0.07)},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := CalculateCommissionFee(decimal.NewFromFloat(tt.args.amount), tt.args.commissionFee); !tt.want.Equal(got) {
				t.Errorf("CalculateCommissionFee() = %v, want %v", got, tt.want)
			}
		})
	}
}
