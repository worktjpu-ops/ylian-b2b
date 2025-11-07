package purchase

import (
	"context"
	"fmt"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/os/gtime"
	"github.com/gogf/gf/v2/util/gconv"
	"github.com/shopspring/decimal"
	"yinglianai.com/internal/consts"
	"yinglianai.com/internal/dao"
	"yinglianai.com/internal/model"
	"yinglianai.com/internal/model/do"
	"yinglianai.com/internal/service"
)

type sPurchasePayment struct {
}

func init() {
	service.RegisterPurchasePayment(NewsPurchasePayment())
}

func NewsPurchasePayment() *sPurchasePayment {
	return &sPurchasePayment{}
}

func (s *sPurchasePayment) List(ctx context.Context, in *model.PurchaseListPaymentInput) (out model.PurchaseListPaymentOutput, err error) {
	return dao.SupplierOrderPayment.Find(ctx, &in.BaseList, in.Where)
}
func (s *sPurchasePayment) Stat(ctx context.Context, in *model.PurchaseStatPaymentInput) (out *model.PurchaseStatPaymentOutput, err error) {
	order, err := dao.SupplierOrder.FindOne(ctx, nil, &do.SupplierOrder{OrderId: in.OrderId, StoreId: in.StoreId})
	if err != nil {
		return nil, err
	}
	if order == nil {
		return nil, gerror.New("订单不存在")
	}
	amountPaid, err := dao.SupplierOrderPayment.Ctx(ctx).Where(do.SupplierOrderPayment{OrderId: in.OrderId, Enable: true}).Sum(dao.SupplierOrderPayment.Columns().Amount)
	if err != nil {
		return nil, err
	}
	pendingAmount, _ := decimal.NewFromFloat(order.OrderAmount).Sub(decimal.NewFromFloat(amountPaid)).Float64()
	out = &model.PurchaseStatPaymentOutput{
		OrderId:       in.OrderId,
		Amount:        order.OrderAmount,
		AmountPaid:    amountPaid,
		PendingAmount: pendingAmount,
	}
	return
}

func (s *sPurchasePayment) Create(ctx context.Context, in *model.PurchaseCreatePaymentInput) (out *model.PurchaseCreatePaymentOutput, err error) {
	var pid int64
	err = dao.SupplierOrderPayment.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		order, err := dao.SupplierOrder.FindOne(ctx, nil, &do.SupplierOrder{OrderId: in.OrderId, StoreId: in.StoreId, OrderType: in.OrderType})
		if err != nil {
			return err
		}
		data := do.SupplierOrderPayment{PayTime: gtime.Now(), PayType: "cash"}
		_ = gconv.Scan(in, &data)
		card, err := dao.StoreBankCard.FindOne(ctx, nil, &do.StoreBankCard{
			BankId: in.PayAccountId, Enable: true,
			SettlementAccountTypeId: []any{consts.SettlementAccountTypeBank, consts.SettlementAccountTypeCash},
		})
		if err != nil {
			return err
		}
		if card == nil {
			return gerror.New("请选择正确的结算账户")
		}
		if card.SettlementAccountTypeId == consts.SettlementAccountTypeBank {
			data.PayType = "bank"
		}
		var record *do.ConsumeRecord
		if in.TradeTypeId == consts.TradeTypePurchase {
			record, err = dao.StoreBankCard.SubToAvailableBalance(ctx, card, in.Amount)
			record.RecordTitle = "采购付款"
		} else if in.TradeTypeId == consts.TradeTypePurchaseRefund {
			record, err = dao.StoreBankCard.AddToAvailableBalance(ctx, card, in.Amount)
			record.RecordTitle = "采购退款"
		} else {
			return gerror.New("不支持的支付类型")
		}
		if err != nil {
			return err
		}
		record.UserId = in.UserId
		record.StoreId = in.StoreId
		record.OrderId = in.OrderId
		record.TradeTypeId = in.TradeTypeId
		record.PaymentTypeId = consts.PAYMENT_TYPE_ONLINE
		record.PaymentChannelId = consts.PAYMENT_CHANNEL_MONEY
		record.PaymentMetId = consts.PAYMENT_MET_MONEY
		recordLastId, err := dao.ConsumeRecord.Add(ctx, record)
		if err != nil {
			return err
		}
		data.FundAccountId = card.BankId
		data.RecordId = recordLastId

		pid, err = dao.SupplierOrderPayment.Add(ctx, &data)
		if err != nil {
			return err
		}
		allAmount, err := dao.SupplierOrderPayment.Ctx(ctx).Where(&do.SupplierOrderPayment{
			OrderId: in.OrderId, StoreId: in.StoreId, Enable: true,
		}).Sum(dao.SupplierOrderPayment.Columns().Amount)
		if err != nil {
			return err
		}
		updateOrder := &do.SupplierOrder{PayState: consts.ORDER_PAID_STATE_PART}
		if decimal.NewFromFloat(order.OrderAmount).Equal(decimal.NewFromFloat(allAmount)) {
			updateOrder.PayState = consts.ORDER_PAID_STATE_YES
		}
		_, err = dao.SupplierOrder.Edit(ctx, order.PriId, updateOrder)
		return err
	})

	return &model.PurchaseCreatePaymentOutput{PayId: pid}, err
}

func (s *sPurchasePayment) MarkAsDisable(ctx context.Context, in *model.PurchasePaymentMakeAsInput) error {
	return dao.SupplierOrderPayment.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		order, err := dao.SupplierOrder.FindOne(ctx, nil, &do.SupplierOrder{OrderId: in.OrderId, StoreId: in.StoreId, OrderType: in.OrderType})
		if err != nil {
			return err
		}
		payment, err := dao.SupplierOrderPayment.FindOne(ctx, nil, &do.SupplierOrderPayment{
			PayId: in.PayId, OrderId: in.OrderId, StoreId: in.StoreId, Enable: true,
		})
		if err != nil {
			return err
		}
		pay, err := dao.SupplierOrderPayment.Edit(ctx, payment.PayId, &do.SupplierOrderPayment{
			VoidRemark: in.VoidRemark,
			Enable:     false,
		})
		if err != nil {
			return err
		}
		if pay == 0 {
			return gerror.New("支付记录不存在")
		}
		if payment.RecordId > 0 {
			_, err = dao.ConsumeRecord.Edit(ctx, payment.RecordId, &do.ConsumeRecord{RecordEnable: false})
			if err != nil {
				return err
			}
		}
		if payment.FundAccountId > 0 {
			card, err := dao.StoreBankCard.FindOne(ctx, nil, &do.StoreBankCard{BankId: payment.FundAccountId})
			if err != nil {
				return err
			}
			var record *do.ConsumeRecord
			if in.TradeTypeId == consts.TradeTypePurchase {
				record, err = dao.StoreBankCard.AddToAvailableBalance(ctx, card, payment.Amount)
				record.RecordTitle = "作废采购付款"
				record.RecordDesc = fmt.Sprintf("采购付款原记录：%d", payment.RecordId)
			} else if in.TradeTypeId == consts.TradeTypePurchaseRefund {
				record, err = dao.StoreBankCard.SubToAvailableBalance(ctx, card, payment.Amount)
				record.RecordTitle = "作废采购退款"
				record.RecordDesc = fmt.Sprintf("采购退款原记录：%d", payment.RecordId)
			} else {
				return gerror.New("不支持的支付类型")
			}
			if err != nil {
				return err
			}
			record.UserId = in.UserId
			record.StoreId = in.StoreId
			record.OrderId = in.OrderId
			record.TradeTypeId = in.TradeTypeId
			record.PaymentTypeId = consts.PAYMENT_TYPE_ONLINE
			record.PaymentChannelId = consts.PAYMENT_CHANNEL_MONEY
			record.PaymentMetId = consts.PAYMENT_MET_MONEY
			_, err = dao.ConsumeRecord.Add(ctx, record)
			if err != nil {
				return err
			}
		}
		allAmount, err := dao.SupplierOrderPayment.Ctx(ctx).Where(&do.SupplierOrderPayment{
			OrderId: in.OrderId, StoreId: in.StoreId, Enable: true,
		}).Sum(dao.SupplierOrderPayment.Columns().Amount)
		if err != nil {
			return err
		}

		updateOrder := &do.SupplierOrder{PayState: consts.ORDER_PAID_STATE_PART}
		if decimal.NewFromFloat(order.OrderAmount).Equal(decimal.NewFromFloat(allAmount)) {
			updateOrder.PayState = consts.ORDER_PAID_STATE_YES
		}
		if decimal.NewFromFloat(allAmount).IsZero() {
			updateOrder.PayState = consts.ORDER_PAID_STATE_NO
		}
		if uint(order.PayState) == updateOrder.PayState.(uint) {
			return nil
		}
		_, err = dao.SupplierOrder.Edit(ctx, order.PriId, updateOrder)
		return err
	})
}
