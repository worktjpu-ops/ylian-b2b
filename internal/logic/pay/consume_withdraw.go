package pay

import (
	"context"
	"fmt"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/os/gtime"
	"yinglianai.com/internal/consts"
	"yinglianai.com/internal/dao"
	"yinglianai.com/internal/model"
	"yinglianai.com/internal/model/do"
	"yinglianai.com/internal/service"
)

type sConsumeWithdraw struct{}

func init() {
	service.RegisterConsumeWithdraw(NewConsumeWithdraw())
}

func NewConsumeWithdraw() *sConsumeWithdraw {
	return &sConsumeWithdraw{}
}

func (s *sConsumeWithdraw) List(ctx context.Context, in *model.ConsumeWithdrawListInput) (out *model.ConsumeWithdrawListOutput, err error) {
	return dao.ConsumeWithdraw.List(ctx, &in.BaseList, in.Where)
}

func (s *sConsumeWithdraw) Create(ctx context.Context, in *model.ConsumeWithdrawCreateInput) (out *model.ConsumeWithdrawCreateOutput, err error) {
	bank, err := dao.StoreBankCard.FindOne(ctx, nil, &do.StoreBankCard{BankId: in.FundAccountId, StoreId: in.StoreId, Enable: true})
	if err != nil {
		return nil, err
	}
	if bank == nil {
		return nil, gerror.New("银行卡不存在,提现失败")
	}
	var lastId int64 = 0
	orderId := service.NumberSeq().GenSeqNo(ctx, consts.SeqTypeWithdraw)
	err = dao.ConsumeWithdraw.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		balance, err := dao.StoreBankCard.GetOnlineBalance(ctx, in.StoreId)
		if err != nil {
			return err
		}
		if balance.Balance < in.RequestAmount {
			return gerror.New("余额不足,提现失败")
		}
		lastId, err = dao.ConsumeWithdraw.Add(ctx, &do.ConsumeWithdraw{
			UserId:        in.UserId,
			StoreId:       in.StoreId,
			OrderId:       orderId,
			RequestAmount: in.RequestAmount,
			State:         consts.WithdrawApplicationStatusPending,
			Remark:        in.Remark,
			FundAccountId: balance.BankId,
			BankName:      bank.BankName,
			CardName:      bank.CardName,
			CardCode:      bank.CardCode,
			CardType:      in.CardType,
			ReceiveType:   "REAL_TIME",
			RequestTime:   gtime.Now(),
		})
		if err != nil {
			return err
		}
		record, bankErr := dao.StoreBankCard.TransferToFrozen(ctx, balance, in.RequestAmount)
		if bankErr != nil {
			return err
		}
		record.OrderId = orderId
		record.UserId = in.UserId
		record.StoreId = in.StoreId
		record.RecordTitle = "申请余额提现"
		record.TradeTypeId = consts.TRADE_TYPE_WITHDRAW
		record.PaymentMetId = consts.PAYMENT_MET_MONEY
		record.PaymentTypeId = consts.PAYMENT_TYPE_ONLINE
		_, err = dao.ConsumeRecord.Add(ctx, record)
		return err
	})

	return &model.ConsumeWithdrawCreateOutput{WithdrawId: lastId}, err
}

func (s *sConsumeWithdraw) Audit(ctx context.Context, in *model.ConsumeWithdrawAuditInput) (err error) {
	where := &do.ConsumeWithdraw{WithdrawId: in.WithdrawId, State: consts.WithdrawApplicationStatusPending}
	err = dao.ConsumeWithdraw.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		withdraw, err := dao.ConsumeWithdraw.FindOne(ctx, nil, where)
		if err != nil {
			return err
		}
		if withdraw == nil {
			return gerror.New("记录不存在,或者状态相同")
		}
		requestId := service.NumberSeq().GenSeqNo(ctx, consts.SeqTypeWithdraw)
		_, err = dao.ConsumeWithdraw.EditWhere(ctx, nil,
			&do.ConsumeWithdraw{
				ReceiveType:    in.ReceiveType,
				RequestId:      requestId,
				State:          in.State,
				OperatorRemark: in.OperatorRemark,
				OperatorUserId: in.UserId,
				OperatorTime:   gtime.Now(),
				Version:        gdb.Raw(fmt.Sprintf("%s + %d", dao.ConsumeWithdraw.Columns().Version, 1)),
			},
			&do.ConsumeWithdraw{WithdrawId: withdraw.WithdrawId, Version: withdraw.Version},
		)
		if err != nil {
			return err
		}
		rollback := func() error {
			balance, err := dao.StoreBankCard.GetOnlineBalance(ctx, withdraw.StoreId)
			if err != nil {
				return err
			}
			record, err := dao.StoreBankCard.TransferFromFrozen(ctx, balance, withdraw.RequestAmount)
			if err != nil {
				return err
			}
			record.OrderId = withdraw.OrderId
			record.UserId = in.UserId
			record.StoreId = withdraw.StoreId
			record.RecordTitle = "余额提现失败回退"
			record.TradeTypeId = consts.TradeTypeWithdrawFail
			record.PaymentMetId = consts.PAYMENT_MET_MONEY
			record.PaymentTypeId = consts.PAYMENT_TYPE_ONLINE
			_, err = dao.ConsumeRecord.Add(ctx, record)
			return err
		}
		if in.State == consts.WithdrawApplicationStatusRejected {
			return rollback()
		}
		res, err := service.PaymentYop().AccountPayOrder(ctx, &model.YopAccountPayOrderInput{
			RequestNo:           requestId,
			OrderAmount:         withdraw.RequestAmount,
			ReceiveType:         withdraw.ReceiveType,
			ReceiverAccountNo:   withdraw.CardCode,
			ReceiverAccountName: withdraw.CardName,
			BankAccountType:     withdraw.CardType,
		})
		if err != nil {
			return err
		}
		if res.Status == "FAIL" {
			_, err = dao.ConsumeWithdraw.Edit(ctx, withdraw.WithdrawId, &do.ConsumeWithdraw{
				State:             consts.WithdrawApplicationStatusFailed,
				ChannelState:      res.Status,
				ChannelFailReason: "提现失败，请重新发起申请",
				Version:           gdb.Raw(fmt.Sprintf("%s + %d", dao.ConsumeWithdraw.Columns().Version, 1)),
			})
			if err != nil {
				return err
			}
			return rollback()
		}
		_, err = dao.ConsumeWithdraw.Edit(ctx, withdraw.WithdrawId, &do.ConsumeWithdraw{
			State: consts.WithdrawApplicationStatusProcessing,
		})
		if err != nil {
			return err
		}
		return nil
	})

	return err
}

// ResultNotify 结果通知
func (s *sConsumeWithdraw) ResultNotify(ctx context.Context, in *model.ConsumeWithdrawResultNotifyInput) error {
	where := &do.ConsumeWithdraw{RequestId: in.Notify.RequestNo, State: consts.WithdrawApplicationStatusProcessing}
	return dao.ConsumeWithdraw.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		withdraw, err := dao.ConsumeWithdraw.FindOne(ctx, nil, where)
		if err != nil {
			return err
		}
		if withdraw == nil {
			return gerror.New("记录不存在")
		}
		state := consts.WithdrawApplicationStatusCompleted
		if in.Notify.Status == "FAIL" {
			state = consts.WithdrawApplicationStatusFailed
		}
		_, err = dao.ConsumeWithdraw.EditWhere(ctx, nil,
			&do.ConsumeWithdraw{
				Notify:            in.NotifyContent,
				State:             state,
				ChannelState:      in.Notify.Status,
				ChannelFailReason: in.Notify.FailReason,
				Version:           gdb.Raw(fmt.Sprintf("%s + %d", dao.ConsumeWithdraw.Columns().Version, 1)),
			},
			&do.ConsumeWithdraw{WithdrawId: withdraw.WithdrawId, Version: withdraw.Version},
		)
		if err != nil {
			return err
		}
		balance, err := dao.StoreBankCard.GetOnlineBalance(ctx, withdraw.StoreId)
		if err != nil {
			return err
		}
		if in.Notify.Status == "FAIL" {
			record, err := dao.StoreBankCard.TransferFromFrozen(ctx, balance, withdraw.RequestAmount)
			if err != nil {
				return err
			}
			record.OrderId = withdraw.OrderId
			record.UserId = consts.ADMIN_PLANTFORM_USERID
			record.StoreId = withdraw.StoreId
			record.RecordTitle = "余额提现失败回退"
			record.TradeTypeId = consts.TradeTypeWithdrawFail
			record.PaymentMetId = consts.PAYMENT_MET_MONEY
			record.PaymentTypeId = consts.PAYMENT_TYPE_ONLINE
			_, err = dao.ConsumeRecord.Add(ctx, record)
			return err
		}
		record, err := dao.StoreBankCard.SubToFrozenBalance(ctx, balance, withdraw.RequestAmount)
		if err != nil {
			return err
		}
		record.OrderId = withdraw.OrderId
		record.UserId = consts.ADMIN_PLANTFORM_USERID
		record.StoreId = withdraw.StoreId
		record.RecordTitle = "余额提现成功"
		record.TradeTypeId = consts.TradeTypeSettlement
		record.PaymentMetId = consts.PAYMENT_MET_MONEY
		record.PaymentTypeId = consts.PAYMENT_TYPE_ONLINE
		_, err = dao.ConsumeRecord.Add(ctx, record)
		return nil
	})
}
