package pay

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"math"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
	"yinglianai.com/internal/consts"
	"yinglianai.com/internal/dao"
	"yinglianai.com/internal/model"
	"yinglianai.com/internal/model/do"
	"yinglianai.com/internal/model/entity"
	"yinglianai.com/internal/service"
	"yinglianai.com/utility/mtime"
)

type sConsumeRecord struct{}

func init() {
	service.RegisterConsumeRecord(NewConsumeRecord())
}

func NewConsumeRecord() *sConsumeRecord {
	return &sConsumeRecord{}
}

// Find 查询数据
func (s *sConsumeRecord) Find(ctx context.Context, in *do.ConsumeRecordListInput) (out []*entity.ConsumeRecord, err error) {
	out, err = dao.ConsumeRecord.Find(ctx, &in.BaseList, in.Where)

	return out, err
}

// List 分页读取
func (s *sConsumeRecord) List(ctx context.Context, in *do.ConsumeRecordListInput) (out *do.ConsumeRecordListOutput, err error) {
	out, err = dao.ConsumeRecord.List(ctx, &in.BaseList, in.Where)

	return out, err
}

// Add 新增
func (s *sConsumeRecord) Add(ctx context.Context, in *do.ConsumeRecord) (lastInsertId int64, err error) {
	lastInsertId, err = dao.ConsumeRecord.Add(ctx, in)
	if err != nil {
		return 0, err
	}
	return lastInsertId, err
}

// Edit 编辑
func (s *sConsumeRecord) Edit(ctx context.Context, in *do.ConsumeRecord) (affected int64, err error) {
	_, err = dao.ConsumeRecord.Edit(ctx, in.ConsumeRecordId, in)

	if err != nil {
		return 0, err
	}
	return
}

// Remove 删除多条记录模式
func (s *sConsumeRecord) Remove(ctx context.Context, id any) (affected int64, err error) {

	affected, err = dao.ConsumeRecord.Remove(ctx, id)

	if err != nil {
		return 0, err
	}

	return affected, err
}

// RecordList 交易记录
func (s *sConsumeRecord) RecordList(ctx context.Context, in *model.SellerConsumeRecordListInput,
) (out *model.SellerConsumeRecordListOutput, err error) {
	out = &model.SellerConsumeRecordListOutput{Page: in.Page, Size: in.Size}

	// 已结算的才会到余额
	subQuery := dao.OrderInfo.Ctx(ctx).
		Fields(dao.OrderInfo.Columns().OrderId).
		Where(dao.OrderInfo.Columns().StoreId, in.StoreId).
		Where(dao.OrderInfo.Columns().OrderIsPaid, consts.ORDER_PAID_STATE_YES)
	if in.RecordType == "balance" {
		subQuery = subQuery.Where(dao.OrderInfo.Columns().OrderIsSettlemented, true)
	} else {
		subQuery = subQuery.
			Where(dao.OrderInfo.Columns().PaymentTypeId, consts.PAYMENT_TYPE_ONLINE).
			Where(dao.OrderInfo.Columns().OrderIsSettlemented, false)
	}

	// 获取当前店铺的所有交易的店铺
	err = dao.ConsumeTrade.Ctx(ctx).
		Fields(
			dao.ConsumeTrade.Columns().OrderId,
			dao.ConsumeTrade.Columns().BuyerStoreId,
			fmt.Sprintf("%s as %s", dao.ConsumeTrade.Columns().TradeAmount, "amount"),
			dao.ConsumeTrade.Columns().CreatedAt,
		).
		WhereIn(dao.ConsumeTrade.Columns().OrderId, subQuery).
		OrderDesc(dao.ConsumeTrade.Columns().CreatedAt).
		Page(in.Page, in.Size).
		ScanAndCount(&out.Items, &out.Records, false)

	out.Total = int(math.Ceil(float64(out.Records) / float64(out.Size)))
	if err != nil || out.Records == 0 {
		return out, err
	}

	storeIds := gdb.ListItemValuesUnique(out.Items, "StoreId")
	err = dao.StoreBase.Ctx(ctx).
		WhereIn(dao.StoreBase.Columns().StoreId, storeIds).
		Limit(len(storeIds)).
		ScanList(&out.Items, "Store", "StoreId")

	if errors.Is(err, sql.ErrNoRows) {
		err = nil
	}
	if err != nil {
		return nil, err
	}
	return
}

// RecordListForSellerPC 供应商交易记录PC版
func (s *sConsumeRecord) RecordListForSellerPC(ctx context.Context, in *model.SellerConsumeRecordPCListInput,
) (out *model.SellerConsumeRecordPCListOutput, err error) {

	out = &model.SellerConsumeRecordPCListOutput{
		Items: make([]*model.SellerConsumeRecordPCVo, 0),
		Page:  in.Page,
		Size:  in.Size,
	}

	// 已结算的才会到余额
	subQuery := dao.OrderInfo.Ctx(ctx).
		Fields(dao.OrderInfo.Columns().OrderId).
		Where(dao.OrderInfo.Columns().StoreId, in.StoreId)

	if in.RecordType == "balance" {
		subQuery = subQuery.Where(dao.OrderInfo.Columns().OrderIsSettlemented, true)
	} else if in.RecordType == "pending_settlement" {
		subQuery = subQuery.
			Where(dao.OrderInfo.Columns().PaymentTypeId, consts.PAYMENT_TYPE_ONLINE).
			Where(dao.OrderInfo.Columns().OrderIsSettlemented, false).
			WhereNotIn(dao.OrderInfo.Columns().OrderStateId, consts.ORDER_STATE_CANCEL).
			WhereNotIn(dao.OrderInfo.Columns().OrderStateId, consts.ORDER_STATE_WAIT_PAY)
	} else if in.RecordType == "all" {
		if in.DealStatus == consts.DealStatusProcess {
			subQuery = subQuery.
				WhereNotIn(dao.OrderInfo.Columns().OrderStateId, consts.ORDER_STATE_FINISH).
				WhereNotIn(dao.OrderInfo.Columns().OrderStateId, consts.ORDER_STATE_CANCEL)
		} else if in.DealStatus == consts.DealStatusPendingSettlement {
			subQuery = subQuery.
				Where(dao.OrderInfo.Columns().PaymentTypeId, consts.PAYMENT_TYPE_ONLINE).
				Where(dao.OrderInfo.Columns().OrderIsSettlemented, false).
				WhereNotIn(dao.OrderInfo.Columns().OrderStateId, consts.ORDER_STATE_CANCEL).
				WhereNotIn(dao.OrderInfo.Columns().OrderStateId, consts.ORDER_STATE_WAIT_PAY)
		} else if in.DealStatus == consts.DealStatusRefund {
			// 退款，则重新直接从base表取
			subQuery = dao.OrderBase.Ctx(ctx).
				Fields(dao.OrderBase.Columns().OrderId).
				Where(dao.OrderBase.Columns().StoreId, in.StoreId).
				WhereNotIn(dao.OrderBase.Columns().ReturnStateId, consts.ReturnStateDefault)
		} else if in.DealStatus == consts.DealStatusSuccess {
			subQuery = subQuery.Where(dao.OrderInfo.Columns().OrderStateId, consts.ORDER_STATE_FINISH)
		} else if in.DealStatus == consts.DealStatusClose {
			subQuery = subQuery.
				Where(dao.OrderInfo.Columns().OrderStateId, consts.ORDER_STATE_CANCEL)
			//Where(dao.OrderBase.Columns().ReturnStateId, consts.ReturnStateDefault)
		} else if in.DealStatus == 0 {
			//all，取全部，则重新直接从trade表里面取，包含商品订单和非商品订单的所有交易
			subQuery = dao.ConsumeTrade.Ctx(ctx).
				Fields(dao.ConsumeTrade.Columns().OrderId).
				Where(dao.ConsumeTrade.Columns().StoreId, in.StoreId)
		}
	}

	if in.OrderId != "" {
		subQuery = subQuery.Where(dao.OrderInfo.Columns().OrderId, in.OrderId)
	}

	// 获取当前店铺的所有交易的店铺
	mTrade := dao.ConsumeTrade.Ctx(ctx).
		Fields(
			dao.ConsumeTrade.Columns().OrderId,
			dao.ConsumeTrade.Columns().TradeTitle,
			dao.ConsumeTrade.Columns().BuyerStoreId,
			dao.ConsumeTrade.Columns().TradeTypeId,
			dao.ConsumeTrade.Columns().PaymentChannelId,
			//dao.ConsumeTrade.Columns().PaymentTypeId,
			fmt.Sprintf("%s as %s", dao.ConsumeTrade.Columns().TradePaymentAmount, "amount"),
			dao.ConsumeTrade.Columns().CreatedAt,
		).
		WhereIn(dao.ConsumeTrade.Columns().OrderId, subQuery).
		WhereIn(dao.ConsumeTrade.Columns().StoreId, in.StoreId)

	if in.StartTime != nil {
		mTrade = mTrade.WhereGTE(dao.ConsumeTrade.Columns().CreatedAt, in.StartTime)
	}
	if in.EndTime != nil {
		mTrade = mTrade.WhereLT(dao.ConsumeTrade.Columns().CreatedAt, in.EndTime)
	}

	err = mTrade.OrderDesc(dao.ConsumeTrade.Columns().CreatedAt).
		Page(in.Page, in.Size).
		ScanAndCount(&out.Items, &out.Records, false)

	out.Total = int(math.Ceil(float64(out.Records) / float64(out.Size)))
	if err != nil || out.Records == 0 {
		return out, err
	}

	orderIds := gdb.ListItemValuesUnique(out.Items, "OrderId")
	err = dao.OrderInfo.Ctx(ctx).
		WhereIn(dao.OrderInfo.Columns().OrderId, orderIds).
		Limit(len(orderIds)).
		ScanList(&out.Items, "OrderInfo", "OrderId")

	err = dao.OrderBase.Ctx(ctx).
		WhereIn(dao.OrderBase.Columns().OrderId, orderIds).
		Limit(len(orderIds)).
		ScanList(&out.Items, "OrderBase", "OrderId")

	if in.DealStatus != 0 {
		for _, item := range out.Items {
			item.DealStatus = in.DealStatus
		}
	} else {
		for _, item := range out.Items {
			//状态优先级：
			//1、待结算
			//2、取消或关闭
			//3、退款
			//4、交易成功
			//5、其它
			if item.OrderBase == nil || item.OrderInfo == nil {
				//非销售订单
				item.DealStatus = consts.DealStatusProcess
			} else {
				if item.OrderInfo.OrderIsSettlemented == false && item.PaymentTypeId == consts.PAYMENT_TYPE_ONLINE {
					item.DealStatus = consts.DealStatusPendingSettlement
				} else if item.OrderInfo.OrderStateId == consts.ORDER_STATE_CANCEL && item.OrderBase.ReturnStateId == uint(consts.ReturnStateDefault) {
					item.DealStatus = consts.DealStatusClose
				} else if item.OrderBase.ReturnStateId != uint(consts.ReturnStateDefault) {
					item.DealStatus = consts.DealStatusRefund
				} else if item.OrderInfo.OrderStateId == consts.ORDER_STATE_FINISH {
					item.DealStatus = consts.DealStatusSuccess
				} else {
					item.DealStatus = consts.DealStatusProcess
				}
			}
		}
	}

	storeIds := gdb.ListItemValuesUnique(out.Items, "StoreId")
	err = dao.StoreBase.Ctx(ctx).
		WhereIn(dao.StoreBase.Columns().StoreId, storeIds).
		Limit(len(storeIds)).
		ScanList(&out.Items, "Store", "StoreId")

	if errors.Is(err, sql.ErrNoRows) {
		err = nil
	}
	if err != nil {
		return nil, err
	}
	return
}

// AccountListForSellerPC 供应商资金对账PC版（账号总览）
func (s *sConsumeRecord) AccountListForSellerPC(ctx context.Context, in *model.SellerAccountListPCInput,
) (out *model.SellerAccountListPCOutput, err error) {
	out = &model.SellerAccountListPCOutput{
		Items: make([]*model.SellerAccountListPCVo, 0),
		Page:  in.Page,
		Size:  in.Size,
	}
	if in.TimeType == "range" {
		// 收入和支出
		incomeExpanse, errIncomeExpanse := s.getIncomeExpanseAmount(ctx, &model.SellerAccountDetailPCInput{
			StoreId:   service.BizCtx().GetStoreId(ctx),
			StartTime: in.StartTime,
			EndTime:   in.EndTime,
		})
		if errIncomeExpanse != nil {
			return out, errIncomeExpanse
		}
		out.Records = 1
		out.Total = 1
		out.Items = append(out.Items, &model.SellerAccountListPCVo{
			CreatedAt:     in.StartTime,
			IncomeAmount:  incomeExpanse.IncomeAmount,
			ExpenseAmount: incomeExpanse.ExpenseAmount,
			AccountType:   consts.STATEMENT_ACCOUNT_TYPE_BALANCE,
		})
		return out, nil
	}

	//销售订单实际分账时间，才是收入的入账时间。同时，也是支出的的入账时间，对应平台手续费
	truncList, errTruncList := s.dealTruncAmountGraph(ctx, &model.SellerAccountListPCInput{
		StoreId:   service.BizCtx().GetStoreId(ctx),
		StartTime: in.StartTime,
		EndTime:   in.EndTime,
		TimeType:  in.TimeType,
	})

	if errTruncList != nil || truncList == nil || len(truncList) == 0 {
		return out, errTruncList
	}

	out.Records = len(truncList)
	out.Total = int(math.Ceil(float64(out.Records) / float64(out.Size)))
	currentNum := out.Size
	if in.Page == out.Total {
		currentNum = out.Records - ((out.Total - 1) * out.Size)
	}

	offNum := (out.Page - 1) * out.Size
	for i := 0; i < currentNum; i++ {
		createdAt, errTime := gtime.StrToTime(truncList[offNum+i].Key)
		if errTime != nil {
			return out, errTime
		}
		out.Items = append(out.Items, &model.SellerAccountListPCVo{
			CreatedAt:     createdAt,
			IncomeAmount:  truncList[offNum+i].Val,
			ExpenseAmount: truncList[offNum+i].Val2,
			AccountType:   consts.STATEMENT_ACCOUNT_TYPE_BALANCE,
		})
	}

	return
}

// getIncomeExpanseAmount 获取某段时间内的，收入和支出金额
func (s *sConsumeRecord) getIncomeExpanseAmount(ctx context.Context, in *model.SellerAccountDetailPCInput) (out *model.SellerAccountIncomeExpanse, err error) {

	m := dao.ConsumeRecord.Ctx(ctx).As("cs").LeftJoin(dao.OrderInfo.Table(), "oi", "cs.order_id = oi.order_id").
		Fields(
			"sum( cs.record_money ) IncomeAmount",
			"sum( cs.record_commission_fee ) ExpenseAmount",
		)

	// 已结算的，才算入账
	m = m.Where("oi."+dao.OrderInfo.Columns().OrderIsSettlemented, true)

	// 对于供应商而言，当前入账的，是销售收入（销售佣金，算支出，会伴随着手续费）
	m = m.WhereIn("cs."+dao.ConsumeRecord.Columns().TradeTypeId, []uint{consts.TRADE_TYPE_SALES})

	if in.StartTime != nil {
		m = m.WhereGTE("oi."+dao.OrderInfo.Columns().OrderSettlementTime, in.StartTime)
	}
	if in.EndTime != nil {
		m = m.WhereLT("oi."+dao.OrderInfo.Columns().OrderSettlementTime, in.EndTime)
	}
	if !g.IsEmpty(in.StoreId) {
		m = m.Where("oi."+dao.OrderInfo.Columns().StoreId, in.StoreId)
		m = m.Where("cs."+dao.ConsumeRecord.Columns().StoreId, in.StoreId)
	}
	if !g.IsEmpty(in.BuyerStoreName) || in.BuyerStoreName != "" {
		mBuyerStoreId := dao.StoreBase.Ctx(ctx).
			Fields(dao.StoreBase.Columns().StoreId).
			WhereLike(dao.StoreBase.Columns().StoreName, "%"+in.BuyerStoreName+"%")
		m = m.WhereIn("oi."+dao.OrderInfo.Columns().BuyerStoreId, mBuyerStoreId)
	}
	if !g.IsEmpty(in.OrderId) || in.OrderId != "" {
		m = m.Where("oi."+dao.OrderInfo.Columns().OrderId, in.OrderId)
	}

	if err := m.Scan(&out); err != nil {
		return out, err
	}

	return out, nil
}

// getStartEndAmount 获取某段时间内的，期初和期末金额
func (s *sConsumeRecord) getStartEndAmount(ctx context.Context, in *model.SellerAccountDetailPCInput) (out *model.SellerAccountStartEnd, err error) {
	out = &model.SellerAccountStartEnd{
		StartAmount: 0,
		EndAmount:   0,
	}

	mStart := dao.ConsumeRecord.Ctx(ctx).As("cs").LeftJoin(dao.OrderInfo.Table(), "oi", "cs.order_id = oi.order_id").
		Fields(
			"sum( cs.record_money ) StartAmount",
		)

	// 已结算的，才算入账
	mStart = mStart.Where("oi."+dao.OrderInfo.Columns().OrderIsSettlemented, true)

	// 对于供应商而言，当前入账的，是销售收入（销售佣金，算支出，会伴随着手续费）
	mStart = mStart.WhereIn("cs."+dao.ConsumeRecord.Columns().TradeTypeId, []uint{consts.TRADE_TYPE_SALES})

	if in.StartTime != nil {
		mStart = mStart.WhereLT("oi."+dao.OrderInfo.Columns().OrderSettlementTime, in.StartTime)
	}
	if !g.IsEmpty(in.StoreId) {
		mStart = mStart.Where("oi."+dao.OrderInfo.Columns().StoreId, in.StoreId)
		mStart = mStart.Where("cs."+dao.ConsumeRecord.Columns().StoreId, in.StoreId)
	}
	if !g.IsEmpty(in.BuyerStoreName) || in.BuyerStoreName != "" {
		mBuyerStoreId := dao.StoreBase.Ctx(ctx).
			Fields(dao.StoreBase.Columns().StoreId).
			WhereLike(dao.StoreBase.Columns().StoreName, "%"+in.BuyerStoreName+"%")
		mStart = mStart.WhereIn("oi."+dao.OrderInfo.Columns().BuyerStoreId, mBuyerStoreId)
	}
	if !g.IsEmpty(in.OrderId) || in.OrderId != "" {
		mStart = mStart.Where("oi."+dao.OrderInfo.Columns().OrderId, in.OrderId)
	}

	if err := mStart.Scan(&out); err != nil {
		return out, err
	}

	mEnd := dao.ConsumeRecord.Ctx(ctx).As("cs").LeftJoin(dao.OrderInfo.Table(), "oi", "cs.order_id = oi.order_id").
		Fields(
			"sum( cs.record_money ) EndAmount",
		)

	// 已结算的，才算入账
	mEnd = mEnd.Where("oi."+dao.OrderInfo.Columns().OrderIsSettlemented, true)

	// 对于供应商而言，当前入账的，是销售收入（销售佣金，算支出，会伴随着手续费）
	mEnd = mEnd.WhereIn("cs."+dao.ConsumeRecord.Columns().TradeTypeId, []uint{consts.TRADE_TYPE_SALES})

	if in.EndTime != nil {
		mEnd = mEnd.WhereLT("oi."+dao.OrderInfo.Columns().OrderSettlementTime, in.EndTime)
	}
	if !g.IsEmpty(in.StoreId) {
		mEnd = mEnd.Where("oi."+dao.OrderInfo.Columns().StoreId, in.StoreId)
		mEnd = mEnd.Where("cs."+dao.ConsumeRecord.Columns().StoreId, in.StoreId)
	}
	if !g.IsEmpty(in.BuyerStoreName) || in.BuyerStoreName != "" {
		mBuyerStoreId := dao.StoreBase.Ctx(ctx).
			Fields(dao.StoreBase.Columns().StoreId).
			WhereLike(dao.StoreBase.Columns().StoreName, "%"+in.BuyerStoreName+"%")
		mEnd = mEnd.WhereIn("oi."+dao.OrderInfo.Columns().BuyerStoreId, mBuyerStoreId)
	}
	if !g.IsEmpty(in.OrderId) || in.OrderId != "" {
		mEnd = mEnd.Where("oi."+dao.OrderInfo.Columns().OrderId, in.OrderId)
	}

	if err := mEnd.Scan(&out); err != nil {
		return out, err
	}

	return out, nil
}

// getSaleAmount 获取某段时间内的，实际订单收入和笔数
func (s *sConsumeRecord) getSaleAmount(ctx context.Context, in *model.SellerAccountDetailPCInput) (out *model.SellerAccountDetailPCVo, err error) {
	out = &model.SellerAccountDetailPCVo{
		Amount: 0,
		Num:    0,
		Type:   consts.STATEMENT_ACCOUNT_RECORD_INCOME_ORDER,
	}

	m := dao.ConsumeRecord.Ctx(ctx).As("cs").LeftJoin(dao.OrderInfo.Table(), "oi", "cs.order_id = oi.order_id").
		Fields(
			"sum( cs.record_money ) Amount",
			"count( cs.record_money ) Num",
		)

	// 已结算的，才算入账
	m = m.Where("oi."+dao.OrderInfo.Columns().OrderIsSettlemented, true)

	// 对于供应商而言，当前入账的，是销售收入（销售佣金，算支出，会伴随着手续费）
	m = m.WhereIn("cs."+dao.ConsumeRecord.Columns().TradeTypeId, []uint{consts.TRADE_TYPE_SALES})

	if in.StartTime != nil {
		m = m.WhereGTE("oi."+dao.OrderInfo.Columns().OrderSettlementTime, in.StartTime)
	}
	if in.EndTime != nil {
		m = m.WhereLT("oi."+dao.OrderInfo.Columns().OrderSettlementTime, in.EndTime)
	}
	if !g.IsEmpty(in.StoreId) {
		m = m.Where("oi."+dao.OrderInfo.Columns().StoreId, in.StoreId)
		m = m.Where("cs."+dao.ConsumeRecord.Columns().StoreId, in.StoreId)
	}

	if err := m.Scan(&out); err != nil {
		return out, err
	}

	return out, nil
}

// getFeeAmount 获取某段时间内的，订单手续费支出和笔数
func (s *sConsumeRecord) getFeeAmount(ctx context.Context, in *model.SellerAccountDetailPCInput) (out *model.SellerAccountDetailPCVo, err error) {
	out = &model.SellerAccountDetailPCVo{
		Amount: 0,
		Num:    0,
		Type:   consts.STATEMENT_ACCOUNT_RECORD_EXPANSE_ORDER_FEE,
	}

	m := dao.ConsumeRecord.Ctx(ctx).As("cs").LeftJoin(dao.OrderInfo.Table(), "oi", "cs.order_id = oi.order_id").
		Fields(
			"sum( cs.record_commission_fee ) Amount",
			"count( cs.record_commission_fee ) Num",
		).
		WhereGT("cs."+dao.ConsumeRecord.Columns().RecordCommissionFee, 0) //手续费大于0，才计入

	// 已结算的，才算入账
	m = m.Where("oi."+dao.OrderInfo.Columns().OrderIsSettlemented, true)

	// 对于供应商而言，当前入账的，是销售收入（销售佣金，算支出，会伴随着手续费）
	m = m.WhereIn("cs."+dao.ConsumeRecord.Columns().TradeTypeId, []uint{consts.TRADE_TYPE_SALES})

	if in.StartTime != nil {
		m = m.WhereGTE("oi."+dao.OrderInfo.Columns().OrderSettlementTime, in.StartTime)
	}
	if in.EndTime != nil {
		m = m.WhereLT("oi."+dao.OrderInfo.Columns().OrderSettlementTime, in.EndTime)
	}
	if !g.IsEmpty(in.StoreId) {
		m = m.Where("oi."+dao.OrderInfo.Columns().StoreId, in.StoreId)
		m = m.Where("cs."+dao.ConsumeRecord.Columns().StoreId, in.StoreId)
	}

	if err := m.Scan(&out); err != nil {
		return out, err
	}

	return out, nil
}

// AccountDetailForSellerPC 供应商资金对账PC版（账号总览的详情）
func (s *sConsumeRecord) AccountDetailForSellerPC(ctx context.Context, in *model.SellerAccountDetailPCInput,
) (out *model.SellerAccountDetailPCOutput, err error) {
	out = &model.SellerAccountDetailPCOutput{
		Items: make([]*model.SellerAccountDetailPCVo, 0),
	}

	out.AccountType = consts.STATEMENT_ACCOUNT_TYPE_BALANCE

	// 收入和支出
	incomeExpanse, errIncomeExpanse := s.getIncomeExpanseAmount(ctx, &model.SellerAccountDetailPCInput{
		StoreId:   service.BizCtx().GetStoreId(ctx),
		StartTime: in.StartTime,
		EndTime:   in.EndTime,
	})
	if errIncomeExpanse != nil {
		return out, errIncomeExpanse
	}
	out.IncomeAmount = incomeExpanse.IncomeAmount
	out.ExpenseAmount = incomeExpanse.ExpenseAmount

	// 期初和期末
	startEnd, errStartEnd := s.getStartEndAmount(ctx, &model.SellerAccountDetailPCInput{
		StoreId:   service.BizCtx().GetStoreId(ctx),
		StartTime: in.StartTime,
		EndTime:   in.EndTime,
	})
	if errStartEnd != nil {
		return out, errStartEnd
	}
	out.StartAmount = startEnd.StartAmount
	out.EndAmount = startEnd.EndAmount

	// 按照入账类型聚类，收入类型和支出类型，每种类型总金额和总笔数
	// 收入类型：实际销售订单收入
	saleAmount, errSaleAmount := s.getSaleAmount(ctx, &model.SellerAccountDetailPCInput{
		StoreId:   service.BizCtx().GetStoreId(ctx),
		StartTime: in.StartTime,
		EndTime:   in.EndTime,
	})
	if errSaleAmount != nil {
		return out, errSaleAmount
	}

	out.Items = append(out.Items, &model.SellerAccountDetailPCVo{
		Amount: saleAmount.Amount,
		Num:    saleAmount.Num,
		Type:   saleAmount.Type,
	})

	// 支出类型：销售订单手续费支出
	feeAmount, errFeeAmount := s.getFeeAmount(ctx, &model.SellerAccountDetailPCInput{
		StoreId:   service.BizCtx().GetStoreId(ctx),
		StartTime: in.StartTime,
		EndTime:   in.EndTime,
	})
	if errFeeAmount != nil {
		return out, errFeeAmount
	}

	out.Items = append(out.Items, &model.SellerAccountDetailPCVo{
		Amount: feeAmount.Amount,
		Num:    feeAmount.Num,
		Type:   feeAmount.Type,
	})

	return
}

// dealTruncAmountGraph 获取入账资金时间线
func (s *sConsumeRecord) dealTruncAmountGraph(ctx context.Context, in *model.SellerAccountListPCInput) ([]*model.SellerAccountTimeline, error) {
	startTime := gtime.Now().AddDate(-1, 0, 0)
	endTime := gtime.Now()

	m := dao.ConsumeRecord.Ctx(ctx).As("cs").LeftJoin(dao.OrderInfo.Table(), "oi", "cs.order_id = oi.order_id").
		Fields(
			"sum( cs.record_money ) y",
			"sum( cs.record_commission_fee ) z",
			fmt.Sprintf("date_trunc('%s', %s) AS %s", in.TimeType, "oi.order_settlement_time", "x"),
			//pgsql_func.DateTrunc("oi.order_settlement_time", "x", in.StartTime.Time, in.EndTime.Time),
		).
		Group("x").
		Order("x asc")

	// 已结算的，才算入账
	m = m.Where("oi."+dao.OrderInfo.Columns().OrderIsSettlemented, true)

	// 对于供应商而言，当前入账的，是销售收入（销售佣金，算支出，会伴随着手续费）
	m = m.WhereIn("cs."+dao.ConsumeRecord.Columns().TradeTypeId, []uint{consts.TRADE_TYPE_SALES})

	if in.StartTime != nil {
		m = m.WhereGTE("oi."+dao.OrderInfo.Columns().OrderSettlementTime, in.StartTime)
		startTime = in.StartTime
	}
	if in.EndTime != nil {
		m = m.WhereLT("oi."+dao.OrderInfo.Columns().OrderSettlementTime, in.EndTime)
		endTime = in.EndTime
	}
	if !g.IsEmpty(in.StoreId) {
		m = m.Where("oi."+dao.OrderInfo.Columns().StoreId, in.StoreId)
		m = m.Where("cs."+dao.ConsumeRecord.Columns().StoreId, in.StoreId)
	}

	trunc := make([]*model.SellerAccountTimeline, 0)
	if err := m.Scan(&trunc); err != nil {
		return trunc, err
	}

	//res = mtime.FullTimeSequence(res, in.StartTime.Time, in.EndTime.Time, "Key")
	trunc = mtime.FullTimeSequenceCustom(trunc, startTime.Time, endTime.Time, "Key", in.TimeType)

	out := make([]*model.SellerAccountTimeline, len(trunc))
	for i, j := 0, len(trunc)-1; i < len(trunc); i, j = i+1, j-1 {
		out[i] = trunc[j]
	}

	return out, nil
}

// getAccountRecordList 获取入账明细列表
func (s *sConsumeRecord) getAccountRecordList(ctx context.Context, in *model.SellerAccountRecordListPCInput) (out *model.SellerAccountRecordPCListOutput, err error) {
	out = &model.SellerAccountRecordPCListOutput{
		Items: make([]*model.SellerStatementRecordPCVo, 0),
		Page:  in.Page,
		Size:  in.Size,
	}

	//startTime := gtime.Now().AddDate(-1, 0, 0)
	//endTime := gtime.Now()

	m := dao.ConsumeRecord.Ctx(ctx).As("cs").LeftJoin(dao.OrderInfo.Table(), "oi", "cs.order_id = oi.order_id").
		Fields(
			"cs.record_money IncomeAmount",
			"cs.record_commission_fee ExpenseAmount",
			"cs.order_id OrderId",
			"cs.payment_type_id PaymentTypeId",
			"cs.record_title RecordTitle",
			"cs.record_time RecordTime",
			"oi.buyer_store_id StoreId",
		)

	// 已结算的，才算入账
	m = m.Where("oi."+dao.OrderInfo.Columns().OrderIsSettlemented, true)

	// 对于供应商而言，当前入账的，是销售收入（销售佣金，算支出，会伴随着手续费）
	m = m.WhereIn("cs."+dao.ConsumeRecord.Columns().TradeTypeId, []uint{consts.TRADE_TYPE_SALES})

	if in.StartTime != nil {
		m = m.WhereGTE("oi."+dao.OrderInfo.Columns().OrderSettlementTime, in.StartTime)
		//startTime = in.StartTime
	}
	if in.EndTime != nil {
		m = m.WhereLT("oi."+dao.OrderInfo.Columns().OrderSettlementTime, in.EndTime)
		//endTime = in.EndTime
	}
	if !g.IsEmpty(in.StoreId) {
		m = m.Where("oi."+dao.OrderInfo.Columns().StoreId, in.StoreId)
		m = m.Where("cs."+dao.ConsumeRecord.Columns().StoreId, in.StoreId)
	}
	if !g.IsEmpty(in.BuyerStoreName) || in.BuyerStoreName != "" {
		mBuyerStoreId := dao.StoreBase.Ctx(ctx).
			Fields(dao.StoreBase.Columns().StoreId).
			WhereLike(dao.StoreBase.Columns().StoreName, "%"+in.BuyerStoreName+"%")
		m = m.WhereIn("oi."+dao.OrderInfo.Columns().BuyerStoreId, mBuyerStoreId)
	}
	if !g.IsEmpty(in.OrderId) || in.OrderId != "" {
		m = m.Where("oi."+dao.OrderInfo.Columns().OrderId, in.OrderId)
	}

	//if in.TradeType != 0 {
	//	if in.TradeType == consts.STATEMENT_ACCOUNT_RECORD_INCOME_ORDER || in.TradeType == consts.STATEMENT_ACCOUNT_RECORD_INCOME {
	//		m = m.Where("cs."+dao.ConsumeRecord.Columns().TradeTypeId, consts.TRADE_TYPE_SALES)
	//	} else if in.TradeType == consts.STATEMENT_ACCOUNT_RECORD_EXPANSE_ORDER_FEE || in.TradeType == consts.STATEMENT_ACCOUNT_RECORD_EXPANSE {
	//		m = m.Where("cs."+dao.ConsumeRecord.Columns().TradeTypeId, consts.TRADE_TYPE_COMMISSION)
	//	}
	//}

	m = m.OrderDesc(dao.OrderInfo.Columns().OrderSettlementTime).
		Page(in.Page, in.Size)

	if err := m.ScanAndCount(&out.Items, &out.Records, false); err != nil {
		return out, err
	}

	out.Total = int(math.Ceil(float64(out.Records) / float64(out.Size)))

	return out, nil
}

// AccountRecordListForSellerPC 供应商资金对账PC版 列表（明细）
func (s *sConsumeRecord) AccountRecordListForSellerPC(ctx context.Context, in *model.SellerAccountRecordListPCInput,
) (out *model.SellerStatementRecordPCListOutput, err error) {
	out = &model.SellerStatementRecordPCListOutput{
		Items: make([]*model.SellerStatementRecordPCVo, 0),
	}

	// 收入和支出
	incomeExpanse, errIncomeExpanse := s.getIncomeExpanseAmount(ctx, &model.SellerAccountDetailPCInput{
		StoreId:        service.BizCtx().GetStoreId(ctx),
		StartTime:      in.StartTime,
		EndTime:        in.EndTime,
		BuyerStoreName: in.BuyerStoreName,
		OrderId:        in.OrderId,
	})
	if errIncomeExpanse != nil {
		return out, errIncomeExpanse
	}
	out.IncomeAmount = incomeExpanse.IncomeAmount
	out.ExpenseAmount = incomeExpanse.ExpenseAmount

	// 期初和期末
	startEnd, errStartEnd := s.getStartEndAmount(ctx, &model.SellerAccountDetailPCInput{
		StoreId:        service.BizCtx().GetStoreId(ctx),
		StartTime:      in.StartTime,
		EndTime:        in.EndTime,
		BuyerStoreName: in.BuyerStoreName,
		OrderId:        in.OrderId,
	})
	if errStartEnd != nil {
		return out, errStartEnd
	}
	out.StartAmount = startEnd.StartAmount
	out.EndAmount = startEnd.EndAmount

	// 获取对账单明细列表
	recordList, errRecordList := s.getAccountRecordList(ctx, &model.SellerAccountRecordListPCInput{
		StoreId:         service.BizCtx().GetStoreId(ctx),
		StartTime:       in.StartTime,
		EndTime:         in.EndTime,
		TradeType:       in.TradeType,
		BuyerStoreName:  in.BuyerStoreName,
		OrderId:         in.OrderId,
		PaginationInput: in.PaginationInput,
	})
	if errRecordList != nil {
		return out, errRecordList
	}

	for _, item := range recordList.Items {
		out.Items = append(out.Items, &model.SellerStatementRecordPCVo{
			AccountType:   consts.STATEMENT_ACCOUNT_TYPE_BALANCE,
			PaymentTypeId: item.PaymentTypeId,
			RecordTime:    item.RecordTime,
			OrderId:       item.OrderId,
			TradeType:     consts.STATEMENT_ACCOUNT_RECORD_INCOME_ORDER,
			StoreId:       item.StoreId,
			IncomeAmount:  item.IncomeAmount,
			ExpenseAmount: item.ExpenseAmount,
			RecordTitle:   item.RecordTitle,
		})
	}

	out.Page = recordList.Page
	out.Records = recordList.Records
	out.Size = recordList.Size
	out.Total = recordList.Total

	storeIds := gdb.ListItemValuesUnique(out.Items, "StoreId")
	err = dao.StoreBase.Ctx(ctx).
		WhereIn(dao.StoreBase.Columns().StoreId, storeIds).
		Limit(len(storeIds)).
		ScanList(&out.Items, "Store", "StoreId")

	return
}

// AccountRecordDetailForSellerPC 供应商资金对账PC版 （明细）
func (s *sConsumeRecord) AccountRecordDetailForSellerPC(ctx context.Context, in *model.SellerAccountRecordDetailPCInput,
) (out *model.SellerStatementRecordDetailPCOutput, err error) {
	out = &model.SellerStatementRecordDetailPCOutput{
		AccountType: consts.STATEMENT_ACCOUNT_TYPE_BALANCE,
		TradeType:   consts.STATEMENT_ACCOUNT_RECORD_INCOME_ORDER,
	}

	m := dao.ConsumeRecord.Ctx(ctx).
		Fields(
			dao.ConsumeRecord.Columns().OrderId,
			dao.ConsumeRecord.Columns().RecordTitle,
			dao.ConsumeRecord.Columns().StoreId,
			dao.ConsumeRecord.Columns().PaymentTypeId,
			fmt.Sprintf("%s as %s", dao.ConsumeRecord.Columns().RecordMoney, "amount"),
			dao.ConsumeRecord.Columns().RecordTime,
		).
		Where(dao.ConsumeRecord.Columns().StoreId, in.StoreId).
		Where(dao.ConsumeRecord.Columns().OrderId, in.OrderId)

	if err := m.Scan(&out); err != nil {
		return out, err
	}
	//订单详细信息
	mOrderBase := dao.OrderBase.Ctx(ctx).Fields("*").
		Where(dao.OrderBase.Columns().StoreId, in.StoreId).
		Where(dao.OrderBase.Columns().OrderId, in.OrderId)

	if err := mOrderBase.Scan(&out.OrderBase); err != nil {
		return out, err
	}
	mOrderInfo := dao.OrderInfo.Ctx(ctx).Fields("*").
		Where(dao.OrderInfo.Columns().StoreId, in.StoreId).
		Where(dao.OrderInfo.Columns().OrderId, in.OrderId)
	if err := mOrderInfo.Scan(&out.OrderInfo); err != nil {
		return out, err
	}
	//采购商信息
	mStore := dao.StoreBase.Ctx(ctx).Fields("*").
		Where(dao.StoreBase.Columns().StoreId, out.OrderBase.BuyerStoreId)

	if err := mStore.Scan(&out.Store); err != nil {
		return out, err
	}

	out.StoreId = out.OrderBase.BuyerStoreId //采用供应商的

	return
}

// RecordListForBuyer 交易记录
func (s *sConsumeRecord) RecordListForBuyer(ctx context.Context, in *model.BuyerConsumeRecordListInput,
) (out *model.BuyerConsumeRecordListOutput, err error) {

	out = &model.BuyerConsumeRecordListOutput{
		Items: make([]*model.BuyerConsumeRecordVo, 0),
		Page:  in.Page,
		Size:  in.Size,
	}

	subQuery := dao.ConsumeRecord.Ctx(ctx).
		Fields(
			dao.ConsumeRecord.Columns().OrderId,
			dao.ConsumeRecord.Columns().RecordTitle,
			dao.ConsumeRecord.Columns().RecordDesc,
			dao.ConsumeRecord.Columns().StoreId,
			dao.ConsumeRecord.Columns().TradeTypeId,
			dao.ConsumeRecord.Columns().PaymentChannelId,
			dao.ConsumeRecord.Columns().PaymentTypeId,
			fmt.Sprintf("%s as %s", dao.ConsumeRecord.Columns().RecordTotal, "amount"),
			dao.ConsumeRecord.Columns().RecordTime,
		).
		Where(dao.ConsumeRecord.Columns().StoreId, in.StoreId)
	if in.RecordType == "balance" {
		//余额（充值和提现）
		subQuery = subQuery.Where(
			subQuery.Builder().Where(dao.ConsumeRecord.Columns().TradeTypeId, consts.TRADE_TYPE_DEPOSIT).
				WhereOr(dao.ConsumeRecord.Columns().TradeTypeId, consts.TRADE_TYPE_WITHDRAW),
		)
	} else if in.RecordType == "balance_deposit" {
		//余额（充值）
		subQuery = subQuery.Where(dao.ConsumeRecord.Columns().TradeTypeId, consts.TRADE_TYPE_DEPOSIT)
	} else if in.RecordType == "balance_withdraw" {
		//余额（提现）
		subQuery = subQuery.Where(dao.ConsumeRecord.Columns().TradeTypeId, consts.TRADE_TYPE_WITHDRAW)
	} else if in.RecordType == "refund_gathering" {
		//退款， <退货收款>
		subQuery = subQuery.Where(dao.ConsumeRecord.Columns().TradeTypeId, consts.TRADE_TYPE_REFUND_GATHERING)
	} else if in.RecordType == "income" {
		//收入
		//subQuery = subQuery.Where(dao.ConsumeRecord.Columns().TradeTypeId, consts.TRADE_TYPE_REFUND_GATHERING)
		subQuery = subQuery.Where(dao.ConsumeRecord.Columns().TradeTypeId, consts.TRADE_TYPE_SALES)
	} else if in.RecordType == "credit" {
		//还款/赊账
		subQuery = subQuery.Where(
			subQuery.Builder().Where(dao.ConsumeRecord.Columns().PaymentTypeId, consts.PAYMENT_TYPE_CREDIT).
				WhereOr(dao.ConsumeRecord.Columns().TradeTypeId, consts.TRADE_TYPE_REPAYMENT),
		)

	} else if in.RecordType == "credit_pay" {
		//赊账
		subQuery = subQuery.Where(dao.ConsumeRecord.Columns().PaymentTypeId, consts.PAYMENT_TYPE_CREDIT)
	} else if in.RecordType == "credit_repay" {
		//赊账还款
		subQuery = subQuery.
			Where(dao.ConsumeRecord.Columns().TradeTypeId, consts.TRADE_TYPE_REPAYMENT)
	} else if in.RecordType == "cash_out" {
		//现款支出
		subQuery = subQuery.Where(
			subQuery.Builder().Where(dao.ConsumeRecord.Columns().PaymentTypeId, consts.PAYMENT_TYPE_ONLINE).
				Where(dao.ConsumeRecord.Columns().TradeTypeId, consts.TRADE_TYPE_SHOPPING).
				WhereOr(dao.ConsumeRecord.Columns().TradeTypeId, consts.TRADE_TYPE_REPAYMENT),
		)
	} else {
		//all的逻辑
	}

	if !g.IsEmpty(in.Search) {
		subQuery = subQuery.
			WhereLike(dao.ConsumeRecord.Columns().RecordTitle, "%"+in.Search+"%")
	}

	err = subQuery.OrderDesc(dao.ConsumeRecord.Columns().RecordTime).
		Page(in.Page, in.Size).
		ScanAndCount(&out.Items, &out.Records, false)

	out.Total = int(math.Ceil(float64(out.Records) / float64(out.Size)))
	if err != nil || out.Records == 0 {
		return out, err
	}

	for _, item := range out.Items {
		if item.TradeTypeId == consts.TRADE_TYPE_REPAYMENT {
			item.RecordTag = "赊账还款"
		} else if item.PaymentTypeId == consts.PAYMENT_TYPE_CREDIT && item.TradeTypeId != consts.TRADE_TYPE_REFUND_GATHERING {
			item.RecordTag = "赊账" //信用支付，且交易类型不是退款
		} else if item.PaymentTypeId == consts.PAYMENT_TYPE_CREDIT && item.TradeTypeId == consts.TRADE_TYPE_REFUND_GATHERING {
			item.RecordTag = "赊账退款" //赊账未还款情况下的退款
		} else if item.PaymentTypeId == consts.PAYMENT_TYPE_ONLINE && item.TradeTypeId == consts.TRADE_TYPE_REFUND_GATHERING {
			item.RecordTag = "退款" //已支付情况下的退款，包括线上支付，赊账已还款的支付
		} else if item.TradeTypeId == consts.TRADE_TYPE_WITHDRAW {
			item.RecordTag = "提现"
		} else if item.TradeTypeId == consts.TRADE_TYPE_DEPOSIT {
			item.RecordTag = "充值"
		} else if item.TradeTypeId == consts.TRADE_TYPE_SHOPPING && item.PaymentTypeId == consts.PAYMENT_TYPE_ONLINE {
			item.RecordTag = "现款支出"
		} else if item.PaymentTypeId == consts.PAYMENT_TYPE_DELIVER {
			item.RecordTag = "货到付款"
		} else if item.PaymentTypeId == consts.PAYMENT_TYPE_OFFLINE {
			item.RecordTag = "线下支付"
		} else {
			item.RecordTag = "其它"
		}
	}

	storeIds := gdb.ListItemValuesUnique(out.Items, "StoreId")
	err = dao.StoreBase.Ctx(ctx).
		WhereIn(dao.StoreBase.Columns().StoreId, storeIds).
		Limit(len(storeIds)).
		ScanList(&out.Items, "Store", "StoreId")

	if errors.Is(err, sql.ErrNoRows) {
		err = nil
	}
	if err != nil {
		return out, err
	}
	return
}
