package analytics

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"math"
	"sort"
	"strings"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
	"github.com/gogf/gf/v2/text/gstr"
	"github.com/gogf/gf/v2/util/gconv"
	"yinglianai.com/internal/consts"
	"yinglianai.com/internal/dao"
	"yinglianai.com/internal/model"
	"yinglianai.com/internal/model/entity"
	"yinglianai.com/internal/service"
	"yinglianai.com/utility/array"
	"yinglianai.com/utility/fyexcel"
	"yinglianai.com/utility/mtime"
	"yinglianai.com/utility/pgsql_func"
)

type sAnalyticsTrade struct{}

func init() {
	service.RegisterAnalyticsTrade(NewAnalyticsTrade())
}

func NewAnalyticsTrade() *sAnalyticsTrade {
	return &sAnalyticsTrade{}
}

// TradeAmount 交易总额
func (s *sAnalyticsTrade) SalesAmount(ctx context.Context, start int64, end int64, buyerId int64) (res interface{}, err error) {
	res, err = dao.AnalyticsTrade.SalesAmount(ctx, start, end, buyerId)

	return
}

// GetTradeUser 获取活跃客户
func (s *sAnalyticsTrade) GetTradeUser(ctx context.Context, in *model.AnalyticsTradeUserInput) (out model.AnalyticsTradeUserOutput, err error) {
	out.Page = in.Page
	out.Size = in.Size
	out.Items = make([]*model.AnalyticsSellerOrderInfoVo, 0)

	err = dao.OrderBase.Ctx(ctx).
		Fields("buyer_store_id, max(created_at) as created_at, sum(order_payment_amount) as order_amount").
		WhereGTE(dao.OrderBase.Columns().CreatedAt, in.StartTime).
		WhereLT(dao.OrderBase.Columns().CreatedAt, in.EndTime).
		Where(dao.OrderBase.Columns().StoreId, in.StoreId).
		Group(dao.OrderBase.Columns().BuyerStoreId).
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

	if err != nil {
		return out, err
	}

	return
}

// GetTradeUserCount 获取交易客户数
func (s *sAnalyticsTrade) GetTradeUserCount(ctx context.Context, in *model.AnalyticsTradeUserCountInput) (out model.AnalyticsTradeUserCountOutput, err error) {
	timeRanges := []timeRange{
		{"", "1 year", "old"},
		{"1 year", "6 months", "year"},
		{"6 months", "3 months", "half_year"},
		{"3 months", "1 month", "quarter"},
		{"1 month", "", "new"},
	}
	status := gdb.Raw(s.generateTimeRangeCaseStatement("last_time", "status", timeRanges))
	subQuery := dao.OrderBase.Ctx(ctx).Fields(dao.OrderBase.Columns().BuyerStoreId, gdb.Raw("MAX(created_at) AS last_time")).
		Where(dao.OrderBase.Columns().StoreId, in.StoreId).
		Group(dao.OrderBase.Columns().BuyerStoreId)

	err = dao.OrderBase.DB().Ctx(ctx).Model("? as cte", subQuery).
		Safe().Fields(status, gdb.Raw(`COUNT(*) AS count`)).
		Group("status").
		Scan(&out)
	return
}

// GetSellerFollowMeCount 获取关注我店铺
func (s *sAnalyticsTrade) GetSellerFollowMeCount(ctx context.Context, in *model.AnalyticsSellerFollowMeCountInput) (
	out model.AnalyticsSellerFollowMeCountOutput, err error) {
	timeRanges := []timeRange{
		{"", "1 year", "old"},
		{"1 year", "6 months", "year"},
		{"6 months", "3 months", "half_year"},
		{"3 months", "1 month", "quarter"},
		{"1 month", "", "new"},
	}
	status := gdb.Raw(s.generateTimeRangeCaseStatement("created_at", "status", timeRanges))
	// 获取当前店铺的所有交易的店铺
	subAllBuyerStoreId := dao.OrderBase.Ctx(ctx).Fields(dao.OrderBase.Columns().BuyerStoreId).
		Where(dao.OrderBase.Columns().StoreId, in.StoreId).
		Group(dao.OrderBase.Columns().BuyerStoreId)

	err = dao.StoreFavorites.Ctx(ctx).Fields(status, gdb.Raw(`COUNT(*) AS count`)).
		Where(dao.StoreFavorites.Columns().FStoreId, in.StoreId).
		Where(dao.StoreFavorites.Columns().FStoreType, consts.StoreTypeSeller).
		WhereNotIn(dao.StoreFavorites.Columns().StoreId, subAllBuyerStoreId).
		Group("status").Scan(&out)
	return
}

// GetSellerFollowMe 获取关注我店铺
func (s *sAnalyticsTrade) GetSellerFollowMe(ctx context.Context, in *model.AnalyticsSellerFollowMeInput) (
	out model.AnalyticsSellerFollowMeOutput, err error) {
	out.Page = in.Page
	out.Size = in.Size
	out.Items = make([]*model.SellerFollowMe, 0)

	// 获取当前店铺的所有交易的店铺
	subAllBuyerStoreId := dao.OrderBase.Ctx(ctx).Fields(dao.OrderBase.Columns().BuyerStoreId).
		Where(dao.OrderBase.Columns().StoreId, in.StoreId).
		Group(dao.OrderBase.Columns().BuyerStoreId)

	err = dao.StoreFavorites.Ctx(ctx).
		Fields("store_id,created_at").
		WhereGTE(dao.OrderBase.Columns().CreatedAt, in.StartTime).
		WhereLT(dao.OrderBase.Columns().CreatedAt, in.EndTime).
		Where(dao.StoreFavorites.Columns().FStoreId, in.StoreId).
		Where(dao.StoreFavorites.Columns().FStoreType, consts.StoreTypeSeller).
		WhereNotIn(dao.StoreFavorites.Columns().StoreId, subAllBuyerStoreId).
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
		return out, err
	}

	return
}

// GetSellerBrowseMe 获取仅浏览无交易的
func (s *sAnalyticsTrade) GetSellerBrowseMe(ctx context.Context, in *model.AnalyticsSellerBrowseMeInput) (
	out model.AnalyticsSellerBrowseMeOutput, err error) {
	out.Page = in.Page
	out.Size = in.Size
	out.Items = make([]*model.SellerFollowMe, 0)

	// 获取当前店铺的所有交易的店铺
	subAllBuyerStoreId := dao.OrderBase.Ctx(ctx).Fields(dao.OrderBase.Columns().BuyerStoreId).
		Where(dao.OrderBase.Columns().StoreId, in.StoreId).
		Group(dao.OrderBase.Columns().BuyerStoreId)

	// 当前店铺的所有商品
	subItems := dao.ProductItem.Ctx(ctx).Fields(dao.ProductItem.Columns().ItemId).Where(dao.ProductItem.Columns().StoreId, in.StoreId)

	err = dao.UserProductBrowse.Ctx(ctx).
		Fields(fmt.Sprintf("%s AS %s", dao.UserProductBrowse.Columns().BrowseStoreId, "store_id"), gdb.Raw(`max(browse_time) as created_at`)).
		WhereGTE(dao.UserProductBrowse.Columns().BrowseTime, in.StartTime).
		WhereLT(dao.UserProductBrowse.Columns().BrowseTime, in.EndTime).
		WhereNotIn(dao.UserProductBrowse.Columns().BrowseStoreId, subAllBuyerStoreId).
		WhereIn(dao.UserProductBrowse.Columns().ItemId, subItems).
		Group(dao.UserProductBrowse.Columns().BrowseStoreId).
		OrderDesc("created_at").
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
		return out, err
	}

	return
}

// GetSellerStockWarn 获取库存告警
func (s *sAnalyticsTrade) GetSellerStockWarn(ctx context.Context, in *model.AnalyticsSellerStockWarnInput) (
	out model.AnalyticsSellerStockWarnOutput, err error) {
	out.Page = in.Page
	out.Size = in.Size
	out.Items = make([]*model.SellerStockWarn, 0)

	err = dao.ProductItem.Ctx(ctx).Fields(
		dao.ProductItem.Columns().ItemId,
		dao.ProductItem.Columns().ItemName,
		dao.ProductItem.Columns().ItemQuantity,
		dao.ProductItem.Columns().ItemMinQuantity,
		dao.ProductItem.Columns().ItemQuantityFrozen,
	).
		Where(dao.ProductItem.Columns().StoreId, in.StoreId).
		Where(gdb.Raw(dao.ProductItem.Columns().ItemQuantity+` < `+dao.ProductItem.Columns().ItemMinQuantity)).
		Page(in.Page, in.Size).
		ScanAndCount(&out.Items, &out.Records, false)

	out.Total = int(math.Ceil(float64(out.Records) / float64(out.Size)))
	if err != nil || out.Records == 0 {
		return out, err
	}

	return
}

// GetSellerOrderWaitShippingCount 获取未发货订单数
func (s *sAnalyticsTrade) GetSellerOrderWaitShippingCount(ctx context.Context, in *model.AnalyticsSellerOrderWaitShippingCountInput) (
	out model.AnalyticsSellerOrderWaitShippingCountOutput, err error) {
	timeRanges := []timeRange{
		{"", "1 week", "old"},
		{"1 week", "3 day", "week"},
		{"3 day", "1 day", "half_week"},
		{"1 day", "", "new"},
	}
	status := gdb.Raw(s.generateTimeRangeCaseStatement("created_at", "status", timeRanges))

	err = dao.OrderBase.Ctx(ctx).Fields(status, gdb.Raw(`COUNT(*) AS count`)).
		WhereIn(dao.OrderBase.Columns().OrderStateId, []uint{consts.ORDER_STATE_PICKING, consts.ORDER_STATE_WAIT_SHIPPING}).
		Where(dao.OrderBase.Columns().StoreId, in.StoreId).
		Group("status").Scan(&out)
	return
}

// GetSellerOrderWaitShipping 获取未发货订单
func (s *sAnalyticsTrade) GetSellerOrderWaitShipping(ctx context.Context, in *model.AnalyticsSellerOrderWaitShippingInput) (
	out model.AnalyticsSellerOrderWaitShippingOutput, err error) {
	out.Page = in.Page
	out.Size = in.Size
	out.Items = make([]*model.AnalyticsSellerOrderInfoVo, 0)

	queryOrderBase := dao.OrderBase.Ctx(ctx)
	if in.EndTime != nil {
		queryOrderBase = queryOrderBase.WhereLT(dao.OrderBase.Columns().CreatedAt, in.EndTime)
	}
	if in.StartTime != nil {
		queryOrderBase = queryOrderBase.WhereGTE(dao.OrderBase.Columns().CreatedAt, in.StartTime)
	}
	err = queryOrderBase.
		Fields("buyer_store_id,order_id,order_payment_amount as order_amount,created_at").
		WhereIn(dao.OrderBase.Columns().OrderStateId, []uint{consts.ORDER_STATE_PICKING, consts.ORDER_STATE_WAIT_SHIPPING}).
		Where(dao.OrderBase.Columns().StoreId, in.StoreId).
		OrderDesc(dao.OrderBase.Columns().CreatedAt).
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

	if err != nil {
		if !errors.Is(err, sql.ErrNoRows) {
			return out, err
		}
		err = nil
	}

	return
}

// GetSellerOrderReceivableCount 获取应收帐款订单数
func (s *sAnalyticsTrade) GetSellerOrderReceivableCount(ctx context.Context, in *model.AnalyticsSellerOrderReceivableCountInput) (
	out model.AnalyticsSellerOrderReceivableCountOutput, err error) {
	timeRanges := []timeRange{
		{"", "1 year", "old"},
		{"1 year", "6 months", "year"},
		{"6 months", "3 months", "half_year"},
		{"3 months", "1 month", "quarter"},
		{"1 month", "", "new"},
	}
	status := gdb.Raw(s.generateTimeRangeCaseStatement("created_at", "status", timeRanges))

	subQuery := dao.OrderInfo.Ctx(ctx).Fields(dao.OrderInfo.Columns().OrderId).
		WhereIn(dao.OrderInfo.Columns().PaymentTypeId, []uint{consts.PAYMENT_TYPE_CREDIT}).
		Where(dao.OrderInfo.Columns().OrderIsSettlemented, false).
		Where(dao.OrderInfo.Columns().StoreId, in.StoreId).
		Where(dao.OrderInfo.Columns().CreditRepayStatus, consts.ORDER_CREDIT_REPAY_STATUS_NEED)

	//err = dao.ConsumeTrade.Ctx(ctx).Fields(status, gdb.Raw(`COUNT(*) AS count`)).
	//	WhereIn(dao.ConsumeTrade.Columns().OrderId, subQuery).
	//	Where(dao.ConsumeTrade.Columns().StoreId, in.StoreId).
	//	Group("status").Scan(&out)

	err = dao.OrderData.Ctx(ctx).Fields(status, gdb.Raw(`COUNT(*) AS count`)).
		WhereIn(dao.OrderData.Columns().OrderId, subQuery).
		WhereGT(dao.OrderData.Columns().RepayAmount, 0).
		Group("status").Scan(&out)

	return
}

// GetSellerOrderReceivable 获取应收帐款订单
func (s *sAnalyticsTrade) GetSellerOrderReceivable(ctx context.Context, in *model.AnalyticsSellerOrderReceivableInput) (
	out *model.AnalyticsSellerOrderReceivableOutput, err error) {
	out = &model.AnalyticsSellerOrderReceivableOutput{
		Page: in.Page, Size: in.Size,
	}
	subQuery := dao.OrderInfo.Ctx(ctx).Fields(dao.OrderInfo.Columns().OrderId).
		WhereGTE(dao.OrderInfo.Columns().CreatedAt, in.StartTime).
		WhereLT(dao.OrderInfo.Columns().CreatedAt, in.EndTime).
		WhereIn(dao.OrderInfo.Columns().PaymentTypeId, []uint{consts.PAYMENT_TYPE_CREDIT}).
		Where(dao.OrderInfo.Columns().OrderIsSettlemented, false).
		Where(dao.OrderInfo.Columns().StoreId, in.StoreId).
		Where(dao.OrderInfo.Columns().CreditRepayStatus, consts.ORDER_CREDIT_REPAY_STATUS_NEED)

	//err = dao.ConsumeTrade.Ctx(ctx).
	//	Fields(
	//		dao.ConsumeTrade.Columns().BuyerStoreId,
	//		dao.ConsumeTrade.Columns().OrderId,
	//		fmt.Sprintf("%s as %s", dao.ConsumeTrade.Columns().OrderPaymentAmount, "order_amount"),
	//		dao.ConsumeTrade.Columns().CreatedAt,
	//	).
	//	WhereIn(dao.ConsumeTrade.Columns().OrderId, subQuery).
	//	OrderDesc(dao.ConsumeTrade.Columns().CreatedAt).
	//	Page(in.Page, in.Size).
	//	ScanAndCount(&out.Items, &out.Records, false)

	err = dao.OrderData.Ctx(ctx).
		Fields(
			"trade_order_info."+dao.OrderInfo.Columns().BuyerStoreId,
			"trade_order_data."+dao.OrderData.Columns().OrderId,
			fmt.Sprintf("%s as %s", dao.OrderData.Columns().RepayAmount, "order_amount"),
			"trade_order_data."+dao.OrderData.Columns().CreatedAt,
		).
		InnerJoin("trade_order_info", "trade_order_data.order_id = trade_order_info.order_id").
		WhereIn(dao.OrderData.Columns().OrderId, subQuery).
		WhereGT(dao.OrderData.Columns().RepayAmount, 0).
		OrderDesc(dao.OrderData.Columns().CreatedAt).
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

	if err != nil {
		if !errors.Is(err, sql.ErrNoRows) {
			return out, err
		}
		err = nil
	}

	return
}

// GetSellerOrderReceivableAmountCount 获取订单数看应收帐款
func (s *sAnalyticsTrade) GetSellerOrderReceivableAmountCount(ctx context.Context, in *model.AnalyticsSellerOrderReceivableAmountCountInput) (
	out model.AnalyticsSellerOrderReceivableAmountCountOutput, err error) {
	conds := []pgsql_func.CaseWhenCond{
		{"repay_amount > 10000", "10k"},
		{"10000 >= repay_amount AND repay_amount > 5000", "5k"},
		{"5000 >= repay_amount AND repay_amount > 3000", "3k"},
		{"3000 >= repay_amount AND repay_amount > 1000", "1k"},
		{"1000 >= repay_amount", "0k"},
	}
	status := gdb.Raw(pgsql_func.CaseWhen(conds, "status", "other"))

	subQuery := dao.OrderInfo.Ctx(ctx).Fields(dao.OrderInfo.Columns().OrderId).
		WhereIn(dao.OrderInfo.Columns().PaymentTypeId, []uint{consts.PAYMENT_TYPE_CREDIT}).
		Where(dao.OrderInfo.Columns().OrderIsSettlemented, false).
		Where(dao.OrderInfo.Columns().CreditRepayStatus, consts.ORDER_CREDIT_REPAY_STATUS_NEED).
		Where(dao.OrderInfo.Columns().StoreId, in.StoreId)

	//err = dao.ConsumeTrade.Ctx(ctx).Fields(status, gdb.Raw(`COUNT(*) AS count`)).
	//	WhereIn(dao.ConsumeTrade.Columns().OrderId, subQuery).
	//	Where(dao.ConsumeTrade.Columns().StoreId, in.StoreId).
	//	Group("status").Scan(&out)

	err = dao.OrderData.Ctx(ctx).Fields(status, gdb.Raw(`COUNT(*) AS count`)).
		WhereIn(dao.OrderData.Columns().OrderId, subQuery).
		WhereGT(dao.OrderData.Columns().RepayAmount, 0).
		Group("status").Scan(&out)

	return
}

// GetSellerOrderReceivableAmount 获取应收帐款订单
func (s *sAnalyticsTrade) GetSellerOrderReceivableAmount(ctx context.Context, in *model.AnalyticsSellerOrderReceivableAmountInput) (
	out *model.AnalyticsSellerOrderReceivableAmountOutput, err error) {
	out = &model.AnalyticsSellerOrderReceivableAmountOutput{
		Page: in.Page, Size: in.Size,
	}
	subQuery := dao.OrderInfo.Ctx(ctx).Fields(dao.OrderInfo.Columns().OrderId).
		WhereIn(dao.OrderInfo.Columns().PaymentTypeId, []uint{consts.PAYMENT_TYPE_CREDIT}).
		Where(dao.OrderInfo.Columns().OrderIsSettlemented, false).
		Where(dao.OrderBase.Columns().StoreId, in.StoreId).
		Where(dao.OrderInfo.Columns().CreditRepayStatus, consts.ORDER_CREDIT_REPAY_STATUS_NEED)

	queryOrderBase := dao.OrderData.Ctx(ctx).
		Fields(
			"trade_order_info."+dao.OrderInfo.Columns().BuyerStoreId,
			"trade_order_data."+dao.OrderData.Columns().OrderId,
			fmt.Sprintf("%s as %s", dao.OrderData.Columns().RepayAmount, "order_amount"),
			"trade_order_data."+dao.OrderData.Columns().CreatedAt,
		).
		InnerJoin("trade_order_info", "trade_order_data.order_id = trade_order_info.order_id").
		WhereIn(dao.OrderData.Columns().OrderId, subQuery).
		WhereGT(dao.OrderData.Columns().RepayAmount, 0)

	if in.EndAmount > 0 {
		queryOrderBase = queryOrderBase.WhereLTE(dao.OrderData.Columns().RepayAmount, in.EndAmount)
	}
	err = queryOrderBase.
		WhereGT(dao.OrderData.Columns().RepayAmount, in.StartAmount).
		OrderDesc(dao.OrderData.Columns().RepayAmount).
		Page(in.Page, in.Size).
		ScanAndCount(&out.Items, &out.Records, false)

	//queryOrderBase := dao.ConsumeTrade.Ctx(ctx).
	//	Fields(
	//		dao.ConsumeTrade.Columns().BuyerStoreId,
	//		dao.ConsumeTrade.Columns().OrderId,
	//		fmt.Sprintf("%s as %s", dao.ConsumeTrade.Columns().OrderPaymentAmount, "order_amount"),
	//		dao.ConsumeTrade.Columns().CreatedAt,
	//	).
	//	WhereIn(dao.ConsumeTrade.Columns().OrderId, subQuery)
	//
	//if in.EndAmount > 0 {
	//	queryOrderBase = queryOrderBase.WhereLTE(dao.ConsumeTrade.Columns().OrderPaymentAmount, in.EndAmount)
	//}
	//err = queryOrderBase.
	//	WhereGT(dao.ConsumeTrade.Columns().OrderPaymentAmount, in.StartAmount).
	//	OrderDesc(dao.ConsumeTrade.Columns().OrderPaymentAmount).
	//	Page(in.Page, in.Size).
	//	ScanAndCount(&out.Items, &out.Records, false)

	out.Total = int(math.Ceil(float64(out.Records) / float64(out.Size)))
	if err != nil || out.Records == 0 {
		return out, err
	}

	storeIds := gdb.ListItemValuesUnique(out.Items, "StoreId")
	err = dao.StoreBase.Ctx(ctx).
		WhereIn(dao.StoreBase.Columns().StoreId, storeIds).
		Limit(len(storeIds)).
		ScanList(&out.Items, "Store", "StoreId")

	if err != nil {
		if !errors.Is(err, sql.ErrNoRows) {
			return out, err
		}
		err = nil
	}

	return
}

// GetSellerOrderReceivableBuyerCount 获取订单数看应收帐款
func (s *sAnalyticsTrade) GetSellerOrderReceivableBuyerCount(ctx context.Context, in *model.AnalyticsSellerOrderReceivableBuyerCountInput) (
	out model.AnalyticsSellerOrderReceivableBuyerCountOutput, err error) {

	subQuery := dao.OrderInfo.Ctx(ctx).Fields(dao.OrderInfo.Columns().OrderId).
		WhereIn(dao.OrderInfo.Columns().PaymentTypeId, []uint{consts.PAYMENT_TYPE_CREDIT}).
		Where(dao.OrderInfo.Columns().OrderIsSettlemented, false).
		Where(dao.OrderInfo.Columns().CreditRepayStatus, consts.ORDER_CREDIT_REPAY_STATUS_NEED).
		Where(dao.OrderInfo.Columns().StoreId, in.StoreId)

	//err = dao.ConsumeTrade.Ctx(ctx).Fields(
	//	dao.ConsumeTrade.Columns().BuyerStoreId,
	//	gdb.Raw(`SUM(order_payment_amount) AS order_amount`),
	//).
	//	WhereIn(dao.ConsumeTrade.Columns().OrderId, subQuery).
	//	Where(dao.ConsumeTrade.Columns().StoreId, in.StoreId).
	//	Group(dao.ConsumeTrade.Columns().BuyerStoreId).Scan(&out)

	err = dao.OrderData.Ctx(ctx).Fields(
		"trade_order_info."+dao.OrderInfo.Columns().BuyerStoreId,
		gdb.Raw(`SUM(repay_amount) AS order_amount`),
	).
		InnerJoin("trade_order_info", "trade_order_data.order_id = trade_order_info.order_id").
		WhereIn(dao.OrderData.Columns().OrderId, subQuery).
		WhereGT(dao.OrderData.Columns().RepayAmount, 0).
		Group(dao.OrderInfo.Columns().BuyerStoreId).Scan(&out)

	if err != nil {
		return
	}

	storeIds := gdb.ListItemValuesUnique(out, "StoreId")
	err = dao.StoreBase.Ctx(ctx).
		WhereIn(dao.StoreBase.Columns().StoreId, storeIds).
		Limit(len(storeIds)).
		ScanList(&out, "Store", "StoreId")

	if err != nil {
		if !errors.Is(err, sql.ErrNoRows) {
			return out, err
		}
		err = nil
	}
	return
}

// GetSellerOrderReceivableBuyer 获取应收帐款订单
func (s *sAnalyticsTrade) GetSellerOrderReceivableBuyer(ctx context.Context, in *model.AnalyticsSellerOrderReceivableBuyerInput) (
	out *model.AnalyticsSellerOrderReceivableBuyerOutput, err error) {
	out = &model.AnalyticsSellerOrderReceivableBuyerOutput{
		Page: in.Page, Size: in.Size,
	}
	subQuery := dao.OrderInfo.Ctx(ctx).Fields(dao.OrderInfo.Columns().OrderId).
		WhereIn(dao.OrderInfo.Columns().PaymentTypeId, []uint{consts.PAYMENT_TYPE_CREDIT}).
		Where(dao.OrderInfo.Columns().OrderIsSettlemented, false).
		Where(dao.OrderInfo.Columns().BuyerStoreId, in.BuyerStoreId).
		Where(dao.OrderInfo.Columns().StoreId, in.StoreId)

	err = dao.OrderData.Ctx(ctx).
		Fields(
			"trade_order_info."+dao.OrderInfo.Columns().BuyerStoreId,
			"trade_order_data."+dao.OrderData.Columns().OrderId,
			fmt.Sprintf("%s as %s", dao.OrderData.Columns().RepayAmount, "order_amount"),
			"trade_order_data."+dao.OrderData.Columns().CreatedAt,
		).
		InnerJoin("trade_order_info", "trade_order_data.order_id = trade_order_info.order_id").
		WhereIn(dao.OrderData.Columns().OrderId, subQuery).
		WhereGT(dao.OrderData.Columns().RepayAmount, 0).
		Page(in.Page, in.Size).
		Order(dao.OrderData.Columns().RepayAmount, "desc").
		ScanAndCount(&out.Items, &out.Records, false)

	//err = dao.ConsumeTrade.Ctx(ctx).
	//	Fields(
	//		dao.ConsumeTrade.Columns().BuyerStoreId,
	//		dao.ConsumeTrade.Columns().OrderId,
	//		fmt.Sprintf("%s as %s", dao.ConsumeTrade.Columns().OrderPaymentAmount, "order_amount"),
	//		dao.ConsumeTrade.Columns().CreatedAt,
	//	).
	//	WhereIn(dao.ConsumeTrade.Columns().OrderId, subQuery).
	//	Page(in.Page, in.Size).
	//	Order(dao.ConsumeTrade.Columns().OrderPaymentAmount, "desc").
	//	ScanAndCount(&out.Items, &out.Records, false)

	out.Total = int(math.Ceil(float64(out.Records) / float64(out.Size)))
	if err != nil || out.Records == 0 {
		return out, err
	}

	storeIds := gdb.ListItemValuesUnique(out.Items, "StoreId")
	err = dao.StoreBase.Ctx(ctx).
		WhereIn(dao.StoreBase.Columns().StoreId, storeIds).
		Limit(len(storeIds)).
		ScanList(&out.Items, "Store", "StoreId")

	if err != nil {
		if !errors.Is(err, sql.ErrNoRows) {
			return out, err
		}
		err = nil
	}

	return
}

// GetSellerOrderTrend 获取订单趋势
func (s *sAnalyticsTrade) GetSellerOrderTrend(ctx context.Context, in *model.AnalyticsSellerOrderTrendInput) (
	out model.AnalyticsSellerOrderTrendOutput, err error) {

	productAmount := make([]*model.AnalyticsSellerOrderTrendItem, 0)
	paymentAmount := make([]*model.AnalyticsSellerOrderTrendItem, 0)

	err = dao.OrderBase.Ctx(ctx).
		Fields(
			`SUM(order_payment_amount) as amount`,
			pgsql_func.DateTrunc("created_at", "time", in.StartTime.Time, in.EndTime.Time),
		).
		Where(dao.OrderBase.Columns().StoreId, in.StoreId).
		WhereIn(dao.OrderBase.Columns().OrderStateId, []uint{
			consts.ORDER_STATE_WAIT_PAID,
			consts.ORDER_STATE_WAIT_REVIEW,
			consts.ORDER_STATE_WAIT_FINANCE_REVIEW,
			consts.ORDER_STATE_PICKING,
			consts.ORDER_STATE_WAIT_SHIPPING,
			consts.ORDER_STATE_SHIPPED,
			consts.ORDER_STATE_RECEIVED,
			consts.ORDER_STATE_FINISH,
		}).
		WhereGTE(dao.OrderBase.Columns().CreatedAt, in.StartTime).
		WhereLT(dao.OrderBase.Columns().CreatedAt, in.EndTime).
		Group("time").
		Scan(&productAmount)

	if err != nil {
		if !errors.Is(err, sql.ErrNoRows) {
			return out, err
		}
		err = nil
	}
	err = dao.ConsumeTrade.Ctx(ctx).
		Fields(
			`SUM(trade_amount) as amount`,
			pgsql_func.DateTrunc("to_timestamp(trade_paid_time / 1000.0)", "time", in.StartTime.Time, in.EndTime.Time),
		).
		WhereGT(dao.ConsumeTrade.Columns().TradePaidTime, 0).
		Where(dao.ConsumeTrade.Columns().StoreId, in.StoreId).
		WhereGTE(dao.ConsumeTrade.Columns().TradePaidTime, in.StartTime.UnixMilli()).
		WhereLT(dao.ConsumeTrade.Columns().TradePaidTime, in.EndTime.UnixMilli()).
		Group("time").
		Scan(&paymentAmount)

	if err != nil {
		if !errors.Is(err, sql.ErrNoRows) {
			return out, err
		}
		err = nil
	}
	out.Product = mtime.FullTimeSequence(productAmount, in.StartTime.Time, in.EndTime.Time, "Time")
	out.Payment = mtime.FullTimeSequence(paymentAmount, in.StartTime.Time, in.EndTime.Time, "Time")

	return
}

// GetAnalyticsSellerOrderStat 获取订单统计
func (s *sAnalyticsTrade) GetAnalyticsSellerOrderStat(ctx context.Context, in *model.AnalyticsSellerOrderStatInput) (
	out *model.AnalyticsSellerOrderStatOutput, err error) {
	out = &model.AnalyticsSellerOrderStatOutput{}
	subQuery := dao.OrderInfo.Ctx(ctx).Fields(dao.OrderInfo.Columns().OrderId).
		WhereIn(dao.OrderInfo.Columns().PaymentTypeId, []uint{consts.PAYMENT_TYPE_CREDIT}).
		Where(dao.OrderInfo.Columns().StoreId, in.StoreId).
		Where(dao.OrderInfo.Columns().OrderIsSettlemented, false).
		Where(dao.OrderInfo.Columns().CreditRepayStatus, consts.ORDER_CREDIT_REPAY_STATUS_NEED)

	//out.Amount, err = dao.OrderBase.Ctx(ctx).
	//	Where(dao.OrderBase.Columns().StoreId, in.StoreId).
	//	WhereIn(dao.OrderBase.Columns().OrderId, subQuery).
	//	Sum(dao.OrderBase.Columns().OrderPaymentAmount)

	out.Amount, err = dao.OrderData.Ctx(ctx).
		WhereIn(dao.OrderData.Columns().OrderId, subQuery).
		Sum(dao.OrderData.Columns().RepayAmount)

	if err != nil {
		return nil, err
	}
	out.WaitShipping, err = dao.OrderBase.Ctx(ctx).
		WhereIn(dao.OrderBase.Columns().OrderStateId, []uint{consts.ORDER_STATE_PICKING, consts.ORDER_STATE_WAIT_SHIPPING}).
		Where(dao.OrderBase.Columns().StoreId, in.StoreId).
		Count()
	if err != nil {
		return nil, err
	}
	out.ActiveUser, err = dao.OrderBase.Ctx(ctx).
		Where(dao.OrderBase.Columns().StoreId, in.StoreId).
		Group(dao.OrderBase.Columns().BuyerStoreId).
		Count()
	if err != nil {
		return nil, err
	}
	out.TradeUser, err = dao.OrderBase.Ctx(ctx).
		Where(dao.OrderBase.Columns().StoreId, in.StoreId).
		Group(dao.OrderBase.Columns().BuyerStoreId).
		Count()
	if err != nil {
		return nil, err
	}
	out.StockWarn, err = dao.ProductItem.Ctx(ctx).
		Where(dao.ProductItem.Columns().StoreId, in.StoreId).
		Where(gdb.Raw(dao.ProductItem.Columns().ItemQuantity + ` < ` + dao.ProductItem.Columns().ItemMinQuantity)).
		Count()
	if err != nil {
		return nil, err
	}

	return
}

type timeRange struct {
	Gte  string
	Lt   string
	Desc string
}

func (s *sAnalyticsTrade) generateTimeRangeCaseStatement(column, as string, timeRanges []timeRange) string {
	conds := make([]pgsql_func.CaseWhenCond, 0, len(timeRanges))
	for _, item := range timeRanges {
		where := make([]string, 0, 2)
		if item.Gte != "" {
			where = append(where, fmt.Sprintf(`NOW() - INTERVAL '%s' <= %s`, item.Gte, column))
		}
		if item.Lt != "" {
			where = append(where, fmt.Sprintf(`%s < NOW() - INTERVAL '%s'`, column, item.Lt))
		}
		conds = append(conds, pgsql_func.CaseWhenCond{
			Cond:   strings.Join(where, " AND "),
			Result: item.Desc,
		})
	}

	return pgsql_func.CaseWhen(conds, as, "other")
}

// GetTimeRangeByTimeType 获取统计周期的时间段（给定时间段和周期类型）
func (s *sAnalyticsTrade) GetTimeRangeByTimeType(in *model.DashBoardTimeRangeInput) (
	out *model.DashboardTimeRangeOutput, err error) {

	//时间段未指定情况下，取本月初，到本月当前天
	startTime, endTime := mtime.Month()
	currentStartTime := gtime.NewFromTimeStamp(startTime)
	currentEndTime := gtime.NewFromTimeStamp(endTime)

	if in.TimeRange.StartTime != nil {
		currentStartTime = in.TimeRange.StartTime
	}
	if in.TimeRange.EndTime != nil {
		currentEndTime = in.TimeRange.EndTime
	}

	previousStartTime := currentStartTime
	previousEndTime := currentEndTime
	lastYearStartTime := currentStartTime.AddDate(-1, 0, 0)
	lastYearEndTime := currentEndTime.AddDate(-1, 0, 0)

	if in.TimeRangeType == "day" {
		previousStartTime = currentStartTime.AddDate(0, 0, -1)
		previousEndTime = currentEndTime.AddDate(0, 0, -1)
	} else if in.TimeRangeType == "week" {
		previousStartTime = currentStartTime.AddDate(0, 0, -7)
		previousEndTime = currentEndTime.AddDate(0, 0, -7)
	} else if in.TimeRangeType == "month" {
		previousStartTime = currentStartTime.AddDate(0, -1, 0)
		previousEndTime = currentEndTime.AddDate(0, -1, 0)
	} else if in.TimeRangeType == "year" {
		previousStartTime = currentStartTime.AddDate(-1, 0, 0)
		previousEndTime = currentEndTime.AddDate(-1, 0, 0)
	} else {
		// range
		// 不需要计算上期，去年，同比和环比等数据
	}

	out = &model.DashboardTimeRangeOutput{
		CurrentStartTime:  currentStartTime,
		CurrentEndTime:    currentEndTime,
		PreviousStartTime: previousStartTime,
		PreviousEndTime:   previousEndTime,
		LastYearStartTime: lastYearStartTime,
		LastYearEndTime:   lastYearEndTime,
	}

	return out, nil
}

// DashboardGrowth 结构体
type DashboardGrowth struct {
	CurrentRangeAmount      float64 // 当前周期金额
	PreviousRangeAmount     float64 // 上期金额
	LastYearSameRangeAmount float64 // 去年同期金额
	SequentialGrowthRate    float64 // 环比增长率
	YearOverYearGrowthRate  float64 // 同比增长率
}

// CalculateGrowthRates 计算环比和同比增长率
// 需要考虑毛利为负的情况，这种是有可能存在的，其它的金额不可能为负
func CalculateGrowthRates(growth []DashboardGrowth) []DashboardGrowth {
	for i := range growth {
		// 初始化环比和同比增长率为0
		growth[i].SequentialGrowthRate = 0
		growth[i].YearOverYearGrowthRate = 0
		// 环比计算
		if growth[i].PreviousRangeAmount != 0 {
			growth[i].SequentialGrowthRate = (growth[i].CurrentRangeAmount - growth[i].PreviousRangeAmount) / math.Abs(growth[i].PreviousRangeAmount) * 100
		}
		// 同比计算
		if growth[i].LastYearSameRangeAmount != 0 {
			growth[i].YearOverYearGrowthRate = (growth[i].CurrentRangeAmount - growth[i].LastYearSameRangeAmount) / math.Abs(growth[i].LastYearSameRangeAmount) * 100
		}
	}
	return growth
}

// CalculateGrowthAndSum 计算总的环比和同比增长率，以及总额
// 需要考虑毛利为负的情况，这种是有可能存在的，其它的金额不可能为负
func CalculateGrowthAndSum(growth []DashboardGrowth) model.DashboardTotalSum {
	out := model.DashboardTotalSum{
		CurrentRangeAmount:       0,
		CurrentRangePercent:      0,
		PreviousRangeAmount:      0,
		PreviousRangePercent:     0,
		LastYearSameRangeAmount:  0,
		LastYearSameRangePercent: 0,
		SequentialGrowthRate:     0,
		YearOverYearGrowthRate:   0,
	}
	for i := range growth {
		out.CurrentRangeAmount = out.CurrentRangeAmount + growth[i].CurrentRangeAmount
		out.PreviousRangeAmount = out.PreviousRangeAmount + growth[i].PreviousRangeAmount
		out.LastYearSameRangeAmount = out.LastYearSameRangeAmount + growth[i].LastYearSameRangeAmount
	}
	// 总环比计算
	if out.PreviousRangeAmount != 0 {
		out.SequentialGrowthRate = (out.CurrentRangeAmount - out.PreviousRangeAmount) / math.Abs(out.PreviousRangeAmount) * 100
	}
	// 总同比计算
	if out.LastYearSameRangeAmount != 0 {
		out.YearOverYearGrowthRate = (out.CurrentRangeAmount - out.LastYearSameRangeAmount) / math.Abs(out.LastYearSameRangeAmount) * 100
	}
	// 占比
	if out.CurrentRangeAmount != 0 {
		out.CurrentRangePercent = 100
	}
	if out.PreviousRangeAmount != 0 {
		out.PreviousRangePercent = 100
	}
	if out.LastYearSameRangeAmount != 0 {
		out.LastYearSameRangePercent = 100
	}
	return out
}

// CalculateSalesAmountTotalCustomerDao 获取营业收入、营业流水(客户维度)
func (s *sAnalyticsTrade) CalculateSalesAmountTotalCustomerDao(ctx context.Context, in *model.SellerDashboardInput) (
	out *model.SellerOrderDashboardOutput, err error) {
	out = &model.SellerOrderDashboardOutput{}

	subQueryOrderBase := dao.OrderBase.Ctx(ctx).
		Fields("trade_order_base."+dao.OrderBase.Columns().OrderId).
		InnerJoin("trade_order_info", "trade_order_base.order_id = trade_order_info.order_id").
		WhereIn("trade_order_base."+dao.OrderBase.Columns().StoreId, in.StoreId).
		WhereNot("trade_order_info."+dao.OrderInfo.Columns().OrderStateId, []uint{consts.ORDER_STATE_CANCEL}).
		WhereNot("trade_order_info."+dao.OrderInfo.Columns().OrderIsPaid, []uint{consts.ORDER_PAID_STATE_NO}).
		WhereGTE("trade_order_base."+dao.OrderBase.Columns().CreatedAt, in.StartTime).
		WhereLT("trade_order_base."+dao.OrderBase.Columns().CreatedAt, in.EndTime)

	query := dao.OrderItem.Ctx(ctx).
		Fields(
			fmt.Sprintf("%s as %s", "trade_order_item."+dao.OrderItem.Columns().BuyerStoreId, "store_id"),
			`SUM(trade_order_item.order_item_payment_amount) as amount`,
		).
		InnerJoin("pt_product_item", "trade_order_item.item_id = pt_product_item.item_id").
		WhereIn("trade_order_item."+dao.OrderItem.Columns().OrderId, subQueryOrderBase)

	if !g.IsEmpty(in.CustomerTagIds) {
		subQueryCustomerTag := dao.StoreCustomerTag.Ctx(ctx).
			Fields(fmt.Sprintf("%s as %s", dao.StoreCustomerTag.Columns().BuyerStoreId, "store_id")).
			Where(dao.StoreCustomerTag.Columns().StoreId, in.StoreId).
			WhereIn(dao.StoreCustomerTag.Columns().TagId, in.CustomerTagIds)
		query = query.WhereIn("trade_order_item."+dao.OrderItem.Columns().BuyerStoreId, subQueryCustomerTag)
	}

	if !g.IsEmpty(in.SalesmanIds) {
		subQueryOrderBase = dao.OrderBase.Ctx(ctx).
			Fields("trade_order_base."+dao.OrderBase.Columns().OrderId).
			WhereIn("trade_order_base."+dao.OrderBase.Columns().EmployeeId, in.SalesmanIds)
		query = query.WhereIn("trade_order_item."+dao.OrderItem.Columns().OrderId, subQueryOrderBase)
	}

	if !g.IsEmpty(in.ProductTagId) {
		subQueryProductTag := dao.ProductIndex.Ctx(ctx).As("px").
			Fields("pbt."+dao.ProductBindTag.Columns().ProductId).
			InnerJoin(dao.ProductBindTag.Table(), "pbt", "px.product_id = pbt.product_id").
			Where("px."+dao.ProductIndex.Columns().StoreId, in.StoreId).
			Where("pbt."+dao.ProductBindTag.Columns().TagId, in.ProductTagId)
		query = query.WhereIn("trade_order_item."+dao.OrderItem.Columns().ProductId, subQueryProductTag)
	}
	if !g.IsEmpty(in.GroupId) {
		subQueryProductGroup := dao.ProductIndex.Ctx(ctx).As("px").
			Fields("psg."+dao.ProductSpuGroup.Columns().ProductId).
			InnerJoin(dao.ProductSpuGroup.Table(), "psg", "px.product_id = psg.product_id").
			Where("px."+dao.ProductIndex.Columns().StoreId, in.StoreId).
			Where("psg."+dao.ProductSpuGroup.Columns().GroupId, in.GroupId)
		query = query.WhereIn("trade_order_item."+dao.OrderItem.Columns().ProductId, subQueryProductGroup)
	}

	if in.Search != "" {
		subQueryStore := dao.StoreInfo.Ctx(ctx).As("si").
			Fields("si."+dao.StoreInfo.Columns().StoreId).
			InnerJoin(dao.StoreBase.Table(), "sb", "si.store_id = sb.store_id")
		subQueryStore = subQueryStore.Where(
			subQueryStore.Builder().WhereLike("sb."+dao.StoreBase.Columns().StoreName, "%"+in.Search+"%").
				WhereOrLike("si."+dao.StoreInfo.Columns().CompanyContacter, "%"+in.Search+"%").
				WhereOrLike("si."+dao.StoreInfo.Columns().CompanyPhone, "%"+in.Search+"%").
				WhereOrLike("si."+dao.StoreInfo.Columns().StoreNumber, "%"+in.Search+"%").
				WhereOrLike("si."+dao.StoreInfo.Columns().CompanyLegalPerson, "%"+in.Search+"%"),
		)
		query = query.WhereIn("trade_order_item."+dao.OrderItem.Columns().BuyerStoreId, subQueryStore)
	}

	query = query.Group("trade_order_item."+dao.OrderItem.Columns().BuyerStoreId).
		Order("amount", "desc")
	errQuery := query.Scan(out)
	if errQuery != nil {
		return out, errQuery
	}

	storeIds := gdb.ListItemValuesUnique(out, "StoreId")
	err = dao.StoreBase.Ctx(ctx).
		WhereIn(dao.StoreBase.Columns().StoreId, storeIds).
		Limit(len(storeIds)).
		ScanList(out, "Store", "StoreId")

	if err != nil {
		return out, err
	}

	buyerStoreIds := make([]uint, 0)

	errScan := gconv.Scan(storeIds, &buyerStoreIds)
	if errScan != nil {
		return out, errScan
	}

	tagMp, errMp := service.StoreTag().GetCustomerTagMap(ctx, in.StoreId, buyerStoreIds)
	if errMp != nil {
		return nil, errMp
	}

	totalAmount := float64(0)
	for i := range *out {
		(*out)[i].CustomerTags = make([]*entity.StoreTag, 0)
		if _, ok := tagMp[(*out)[i].StoreId]; ok {
			(*out)[i].CustomerTags = tagMp[(*out)[i].StoreId]
		}
		totalAmount = totalAmount + (*out)[i].Amount
	}
	// 求占比
	for i := range *out {
		if totalAmount != 0 {
			(*out)[i].Percent = (*out)[i].Amount / totalAmount * 100
		} else {
			(*out)[i].Percent = 0
		}
	}

	return
}

// CalculateRealAmountTotalCustomerDao 获取实收金额(客户维度)
func (s *sAnalyticsTrade) CalculateRealAmountTotalCustomerDao(ctx context.Context, in *model.SellerDashboardInput) (
	out *model.SellerOrderDashboardOutput, err error) {
	out = &model.SellerOrderDashboardOutput{}

	//subQueryOrderBase := dao.ConsumeTrade.Ctx(ctx).
	//	Fields("pay_consume_trade."+dao.ConsumeTrade.Columns().OrderId).
	//	Where("pay_consume_trade."+dao.ConsumeTrade.Columns().StoreId, in.StoreId).
	//	WhereGT("pay_consume_trade."+dao.ConsumeTrade.Columns().TradePaidTime, 0).
	//	WhereGTE(dao.ConsumeTrade.Columns().TradePaidTime, in.StartTime.UnixMilli()).
	//	WhereLT(dao.ConsumeTrade.Columns().TradePaidTime, in.EndTime.UnixMilli())

	subQueryOrderBase := dao.OrderInfo.Ctx(ctx).Fields(dao.OrderInfo.Columns().OrderId).
		Where(dao.OrderInfo.Columns().OrderIsSettlemented, true).
		Where(dao.OrderInfo.Columns().StoreId, in.StoreId)

	query := dao.OrderItem.Ctx(ctx).
		Fields(
			fmt.Sprintf("%s as %s", "trade_order_item."+dao.OrderItem.Columns().BuyerStoreId, "store_id"),
			`COALESCE(SUM(trade_order_item.order_item_payment_amount - trade_order_item.order_item_return_agree_amount), 0) as amount`,
		).
		Where("trade_order_item."+dao.OrderItem.Columns().StoreId, in.StoreId).
		WhereGTE("trade_order_item."+dao.OrderItem.Columns().CreatedAt, in.StartTime).
		WhereLT("trade_order_item."+dao.OrderItem.Columns().CreatedAt, in.EndTime).
		WhereIn("trade_order_item."+dao.OrderItem.Columns().OrderId, subQueryOrderBase)

	if !g.IsEmpty(in.CustomerTagIds) {
		subQuery := dao.StoreCustomerTag.Ctx(ctx).
			Fields(fmt.Sprintf("%s as %s", dao.StoreCustomerTag.Columns().BuyerStoreId, "store_id")).
			Where(dao.StoreCustomerTag.Columns().StoreId, in.StoreId).
			WhereIn(dao.StoreCustomerTag.Columns().TagId, in.CustomerTagIds)
		query = query.WhereIn("trade_order_item."+dao.OrderItem.Columns().BuyerStoreId, subQuery)
	}

	if !g.IsEmpty(in.SalesmanIds) {
		subQuery := dao.OrderBase.Ctx(ctx).
			Fields(dao.OrderBase.Columns().OrderId).
			Where(dao.OrderBase.Columns().StoreId, in.StoreId).
			WhereIn(dao.OrderBase.Columns().EmployeeId, in.SalesmanIds)
		query = query.WhereIn("trade_order_item."+dao.OrderItem.Columns().OrderId, subQuery)
	}

	if !g.IsEmpty(in.ProductTagId) {
		subQueryProductTag := dao.ProductIndex.Ctx(ctx).As("px").
			Fields("pbt."+dao.ProductBindTag.Columns().ProductId).
			InnerJoin(dao.ProductBindTag.Table(), "pbt", "px.product_id = pbt.product_id").
			Where("px."+dao.ProductIndex.Columns().StoreId, in.StoreId).
			Where("pbt."+dao.ProductBindTag.Columns().TagId, in.ProductTagId)
		query = query.WhereIn("trade_order_item."+dao.OrderItem.Columns().ProductId, subQueryProductTag)
	}
	if !g.IsEmpty(in.GroupId) {
		subQueryProductGroup := dao.ProductIndex.Ctx(ctx).As("px").
			Fields("psg."+dao.ProductSpuGroup.Columns().ProductId).
			InnerJoin(dao.ProductSpuGroup.Table(), "psg", "px.product_id = psg.product_id").
			Where("px."+dao.ProductIndex.Columns().StoreId, in.StoreId).
			Where("psg."+dao.ProductSpuGroup.Columns().GroupId, in.GroupId)

		subQueryOrder := dao.OrderItem.Ctx(ctx).
			Fields(dao.OrderItem.Columns().OrderId).
			Where(dao.OrderItem.Columns().StoreId, in.StoreId).
			WhereIn(dao.OrderItem.Columns().ProductId, subQueryProductGroup)
		query = query.WhereIn("trade_order_item."+dao.OrderItem.Columns().OrderId, subQueryOrder)
	}

	if in.Search != "" {
		subQuery := dao.StoreInfo.Ctx(ctx).As("si").
			Fields("si."+dao.StoreInfo.Columns().StoreId).
			InnerJoin(dao.StoreBase.Table(), "sb", "si.store_id = sb.store_id")
		subQuery = subQuery.Where(
			subQuery.Builder().WhereLike("sb."+dao.StoreBase.Columns().StoreName, "%"+in.Search+"%").
				WhereOrLike("si."+dao.StoreInfo.Columns().CompanyContacter, "%"+in.Search+"%").
				WhereOrLike("si."+dao.StoreInfo.Columns().CompanyPhone, "%"+in.Search+"%").
				WhereOrLike("si."+dao.StoreInfo.Columns().StoreNumber, "%"+in.Search+"%").
				WhereOrLike("si."+dao.StoreInfo.Columns().CompanyLegalPerson, "%"+in.Search+"%"),
		)
		query = query.WhereIn("trade_order_item."+dao.OrderItem.Columns().BuyerStoreId, subQuery)
	}

	query = query.Group("trade_order_item." + dao.OrderItem.Columns().BuyerStoreId)
	errQuery := query.Scan(out)
	if errQuery != nil {
		return out, errQuery
	}

	storeIds := gdb.ListItemValuesUnique(out, "StoreId")
	err = dao.StoreBase.Ctx(ctx).
		WhereIn(dao.StoreBase.Columns().StoreId, storeIds).
		Limit(len(storeIds)).
		ScanList(out, "Store", "StoreId")

	if err != nil {
		return out, err
	}

	buyerStoreIds := make([]uint, 0)

	errScan := gconv.Scan(storeIds, &buyerStoreIds)
	if errScan != nil {
		return out, errScan
	}

	tagMp, errMp := service.StoreTag().GetCustomerTagMap(ctx, in.StoreId, buyerStoreIds)
	if errMp != nil {
		return nil, errMp
	}

	totalAmount := float64(0)
	for i := range *out {
		(*out)[i].CustomerTags = make([]*entity.StoreTag, 0)
		if _, ok := tagMp[(*out)[i].StoreId]; ok {
			(*out)[i].CustomerTags = tagMp[(*out)[i].StoreId]
		}
		totalAmount = totalAmount + (*out)[i].Amount
	}
	// 求占比
	for i := range *out {
		if totalAmount != 0 {
			(*out)[i].Percent = (*out)[i].Amount / totalAmount * 100
		} else {
			(*out)[i].Percent = 0
		}
	}

	return
}

// CalculateProfitAmountTotalCustomerDao 获取营业毛利(客户维度)
func (s *sAnalyticsTrade) CalculateProfitAmountTotalCustomerDao(ctx context.Context, in *model.SellerDashboardInput) (
	out *model.SellerOrderDashboardOutput, err error) {
	out = &model.SellerOrderDashboardOutput{}

	subQuery := dao.OrderBase.Ctx(ctx).
		Fields("trade_order_base."+dao.OrderBase.Columns().OrderId).
		InnerJoin("trade_order_info", "trade_order_base.order_id = trade_order_info.order_id").
		WhereIn("trade_order_base."+dao.OrderBase.Columns().StoreId, in.StoreId).
		WhereNot("trade_order_info."+dao.OrderInfo.Columns().OrderStateId, []uint{consts.ORDER_STATE_CANCEL}).
		WhereNot("trade_order_info."+dao.OrderInfo.Columns().OrderIsPaid, []uint{consts.ORDER_PAID_STATE_NO})

	query := dao.OrderItem.Ctx(ctx).
		Fields(
			fmt.Sprintf("%s as %s", dao.OrderItem.Columns().BuyerStoreId, "store_id"),
			`SUM(order_item_payment_amount - item_cost_price) as amount`,
		).
		WhereIn(dao.OrderItem.Columns().StoreId, in.StoreId).
		WhereIn(dao.OrderItem.Columns().OrderId, subQuery).
		WhereGTE(dao.OrderItem.Columns().CreatedAt, in.StartTime).
		WhereLT(dao.OrderItem.Columns().CreatedAt, in.EndTime)

	if !g.IsEmpty(in.CustomerTagIds) {
		subQueryTag := dao.StoreCustomerTag.Ctx(ctx).
			Fields(fmt.Sprintf("%s as %s", dao.StoreCustomerTag.Columns().BuyerStoreId, "store_id")).
			Where(dao.StoreCustomerTag.Columns().StoreId, in.StoreId).
			WhereIn(dao.StoreCustomerTag.Columns().TagId, in.CustomerTagIds)
		query = query.WhereIn("trade_order_item."+dao.OrderItem.Columns().BuyerStoreId, subQueryTag)
	}

	if !g.IsEmpty(in.ProductTagId) {
		subQueryProductTag := dao.ProductIndex.Ctx(ctx).As("px").
			Fields("pbt."+dao.ProductBindTag.Columns().ProductId).
			InnerJoin(dao.ProductBindTag.Table(), "pbt", "px.product_id = pbt.product_id").
			Where("px."+dao.ProductIndex.Columns().StoreId, in.StoreId).
			Where("pbt."+dao.ProductBindTag.Columns().TagId, in.ProductTagId)
		query = query.WhereIn("trade_order_item."+dao.OrderItem.Columns().ProductId, subQueryProductTag)
	}
	if !g.IsEmpty(in.GroupId) {
		subQueryProductGroup := dao.ProductIndex.Ctx(ctx).As("px").
			Fields("psg."+dao.ProductSpuGroup.Columns().ProductId).
			InnerJoin(dao.ProductSpuGroup.Table(), "psg", "px.product_id = psg.product_id").
			Where("px."+dao.ProductIndex.Columns().StoreId, in.StoreId).
			Where("psg."+dao.ProductSpuGroup.Columns().GroupId, in.GroupId)
		query = query.WhereIn("trade_order_item."+dao.OrderItem.Columns().ProductId, subQueryProductGroup)
	}

	if in.Search != "" {
		subQuerySearch := dao.StoreInfo.Ctx(ctx).As("si").
			Fields("si."+dao.StoreInfo.Columns().StoreId).
			InnerJoin(dao.StoreBase.Table(), "sb", "si.store_id = sb.store_id")
		subQuerySearch = subQuerySearch.Where(
			subQuerySearch.Builder().WhereLike("sb."+dao.StoreBase.Columns().StoreName, "%"+in.Search+"%").
				WhereOrLike("si."+dao.StoreInfo.Columns().CompanyContacter, "%"+in.Search+"%").
				WhereOrLike("si."+dao.StoreInfo.Columns().CompanyPhone, "%"+in.Search+"%").
				WhereOrLike("si."+dao.StoreInfo.Columns().StoreNumber, "%"+in.Search+"%").
				WhereOrLike("si."+dao.StoreInfo.Columns().CompanyLegalPerson, "%"+in.Search+"%"),
		)
		query = query.WhereIn("trade_order_item."+dao.OrderItem.Columns().BuyerStoreId, subQuerySearch)
	}

	query = query.Group("trade_order_item." + dao.OrderItem.Columns().BuyerStoreId)
	errQuery := query.Scan(out)

	if errQuery != nil {
		return out, errQuery
	}

	storeIds := gdb.ListItemValuesUnique(out, "StoreId")
	err = dao.StoreBase.Ctx(ctx).
		WhereIn(dao.StoreBase.Columns().StoreId, storeIds).
		Limit(len(storeIds)).
		ScanList(out, "Store", "StoreId")

	if err != nil {
		return out, err
	}

	buyerStoreIds := make([]uint, 0)

	errScan := gconv.Scan(storeIds, &buyerStoreIds)
	if errScan != nil {
		return out, errScan
	}

	tagMp, errMp := service.StoreTag().GetCustomerTagMap(ctx, in.StoreId, buyerStoreIds)
	if errMp != nil {
		return nil, errMp
	}

	totalAmount := float64(0)
	for i := range *out {
		(*out)[i].CustomerTags = make([]*entity.StoreTag, 0)
		if _, ok := tagMp[(*out)[i].StoreId]; ok {
			(*out)[i].CustomerTags = tagMp[(*out)[i].StoreId]
		}
		totalAmount = totalAmount + (*out)[i].Amount
	}
	// 求占比
	for i := range *out {
		if totalAmount != 0 {
			(*out)[i].Percent = (*out)[i].Amount / totalAmount * 100
		} else {
			(*out)[i].Percent = 0
		}
	}

	return
}

// CalculateCostAmountTotalCustomerDao 获取营业成本(客户维度)
func (s *sAnalyticsTrade) CalculateCostAmountTotalCustomerDao(ctx context.Context, in *model.SellerDashboardInput) (
	out *model.SellerOrderDashboardOutput, err error) {
	out = &model.SellerOrderDashboardOutput{}

	subQuery := dao.OrderBase.Ctx(ctx).
		Fields("trade_order_base."+dao.OrderBase.Columns().OrderId).
		InnerJoin("trade_order_info", "trade_order_base.order_id = trade_order_info.order_id").
		WhereIn("trade_order_base."+dao.OrderBase.Columns().StoreId, in.StoreId).
		WhereNot("trade_order_info."+dao.OrderInfo.Columns().OrderStateId, []uint{consts.ORDER_STATE_CANCEL}).
		WhereNot("trade_order_info."+dao.OrderInfo.Columns().OrderIsPaid, []uint{consts.ORDER_PAID_STATE_NO})

	query := dao.OrderItem.Ctx(ctx).
		Fields(
			fmt.Sprintf("%s as %s", dao.OrderItem.Columns().BuyerStoreId, "store_id"),
			`SUM(item_cost_price) as amount`,
		).
		WhereIn(dao.OrderItem.Columns().StoreId, in.StoreId).
		WhereIn(dao.OrderItem.Columns().OrderId, subQuery).
		WhereGTE(dao.OrderItem.Columns().CreatedAt, in.StartTime).
		WhereLT(dao.OrderItem.Columns().CreatedAt, in.EndTime)

	if !g.IsEmpty(in.CustomerTagIds) {
		subQueryTag := dao.StoreCustomerTag.Ctx(ctx).
			Fields(fmt.Sprintf("%s as %s", dao.StoreCustomerTag.Columns().BuyerStoreId, "store_id")).
			Where(dao.StoreCustomerTag.Columns().StoreId, in.StoreId).
			WhereIn(dao.StoreCustomerTag.Columns().TagId, in.CustomerTagIds)
		query = query.WhereIn("trade_order_item."+dao.OrderItem.Columns().BuyerStoreId, subQueryTag)
	}

	if !g.IsEmpty(in.ProductTagId) {
		subQueryProductTag := dao.ProductIndex.Ctx(ctx).As("px").
			Fields("pbt."+dao.ProductBindTag.Columns().ProductId).
			InnerJoin(dao.ProductBindTag.Table(), "pbt", "px.product_id = pbt.product_id").
			Where("px."+dao.ProductIndex.Columns().StoreId, in.StoreId).
			Where("pbt."+dao.ProductBindTag.Columns().TagId, in.ProductTagId)
		query = query.WhereIn("trade_order_item."+dao.OrderItem.Columns().ProductId, subQueryProductTag)
	}
	if !g.IsEmpty(in.GroupId) {
		subQueryProductGroup := dao.ProductIndex.Ctx(ctx).As("px").
			Fields("psg."+dao.ProductSpuGroup.Columns().ProductId).
			InnerJoin(dao.ProductSpuGroup.Table(), "psg", "px.product_id = psg.product_id").
			Where("px."+dao.ProductIndex.Columns().StoreId, in.StoreId).
			Where("psg."+dao.ProductSpuGroup.Columns().GroupId, in.GroupId)
		query = query.WhereIn("trade_order_item."+dao.OrderItem.Columns().ProductId, subQueryProductGroup)
	}

	if in.Search != "" {
		subQuerySearch := dao.StoreInfo.Ctx(ctx).As("si").
			Fields("si."+dao.StoreInfo.Columns().StoreId).
			InnerJoin(dao.StoreBase.Table(), "sb", "si.store_id = sb.store_id")
		subQuerySearch = subQuerySearch.Where(
			subQuerySearch.Builder().WhereLike("sb."+dao.StoreBase.Columns().StoreName, "%"+in.Search+"%").
				WhereOrLike("si."+dao.StoreInfo.Columns().CompanyContacter, "%"+in.Search+"%").
				WhereOrLike("si."+dao.StoreInfo.Columns().CompanyPhone, "%"+in.Search+"%").
				WhereOrLike("si."+dao.StoreInfo.Columns().StoreNumber, "%"+in.Search+"%").
				WhereOrLike("si."+dao.StoreInfo.Columns().CompanyLegalPerson, "%"+in.Search+"%"),
		)
		query = query.WhereIn("trade_order_item."+dao.OrderItem.Columns().BuyerStoreId, subQuerySearch)
	}

	query = query.Group("trade_order_item." + dao.OrderItem.Columns().BuyerStoreId)
	errQuery := query.Scan(out)

	if errQuery != nil {
		return out, errQuery
	}

	storeIds := gdb.ListItemValuesUnique(out, "StoreId")
	err = dao.StoreBase.Ctx(ctx).
		WhereIn(dao.StoreBase.Columns().StoreId, storeIds).
		Limit(len(storeIds)).
		ScanList(out, "Store", "StoreId")

	if err != nil {
		return out, err
	}

	buyerStoreIds := make([]uint, 0)

	errScan := gconv.Scan(storeIds, &buyerStoreIds)
	if errScan != nil {
		return out, errScan
	}

	tagMp, errMp := service.StoreTag().GetCustomerTagMap(ctx, in.StoreId, buyerStoreIds)
	if errMp != nil {
		return nil, errMp
	}

	totalAmount := float64(0)
	for i := range *out {
		(*out)[i].CustomerTags = make([]*entity.StoreTag, 0)
		if _, ok := tagMp[(*out)[i].StoreId]; ok {
			(*out)[i].CustomerTags = tagMp[(*out)[i].StoreId]
		}
		totalAmount = totalAmount + (*out)[i].Amount
	}
	// 求占比
	for i := range *out {
		if totalAmount != 0 {
			(*out)[i].Percent = (*out)[i].Amount / totalAmount * 100
		} else {
			(*out)[i].Percent = 0
		}
	}

	return
}

// CalculateSpuGroupSaleAmountDao 获取商品Spu（纯按品类）销售金额
func (s *sAnalyticsTrade) CalculateSpuGroupSaleAmountDao(ctx context.Context, in *model.SellerDashboardInput) (
	out *model.SellerOrderDashboardSpuGroupOutput, err error) {
	out = &model.SellerOrderDashboardSpuGroupOutput{}

	productList := &model.SellerOrderDashboardSpuOutput{}

	subQuery := dao.OrderBase.Ctx(ctx).
		Fields("trade_order_base."+dao.OrderBase.Columns().OrderId).
		InnerJoin("trade_order_info", "trade_order_base.order_id = trade_order_info.order_id").
		WhereIn("trade_order_base."+dao.OrderBase.Columns().StoreId, in.StoreId).
		WhereNot("trade_order_info."+dao.OrderInfo.Columns().OrderStateId, []uint{consts.ORDER_STATE_CANCEL}).
		WhereNot("trade_order_info."+dao.OrderInfo.Columns().OrderIsPaid, []uint{consts.ORDER_PAID_STATE_NO})

	query := dao.OrderItem.Ctx(ctx).
		Fields(
			"trade_order_item."+dao.OrderItem.Columns().ProductId,
			`SUM(trade_order_item.order_item_payment_amount) as amount`,
		).
		InnerJoin("pt_product_item", "trade_order_item.item_id = pt_product_item.item_id").
		WhereIn("trade_order_item."+dao.OrderItem.Columns().StoreId, in.StoreId).
		WhereIn("trade_order_item."+dao.OrderItem.Columns().OrderId, subQuery).
		WhereGTE("trade_order_item."+dao.OrderItem.Columns().CreatedAt, in.StartTime).
		WhereLT("trade_order_item."+dao.OrderItem.Columns().CreatedAt, in.EndTime)

	//如果传入的tagId为0，即表明选择对象为无标签客户，这里需要特殊处理下
	if len(in.CustomerTagIds) == 1 && in.CustomerTagIds[0] == 0 {
		subQueryTag := dao.StoreCustomerTag.Ctx(ctx).
			Fields(fmt.Sprintf("%s as %s", dao.StoreCustomerTag.Columns().BuyerStoreId, "store_id")).
			Where(dao.StoreCustomerTag.Columns().StoreId, in.StoreId)
		query = query.WhereNotIn("trade_order_item."+dao.OrderItem.Columns().BuyerStoreId, subQueryTag)
	} else if !g.IsEmpty(in.CustomerTagIds) {
		subQueryTag := dao.StoreCustomerTag.Ctx(ctx).
			Fields(fmt.Sprintf("%s as %s", dao.StoreCustomerTag.Columns().BuyerStoreId, "store_id")).
			Where(dao.StoreCustomerTag.Columns().StoreId, in.StoreId).
			WhereIn(dao.StoreCustomerTag.Columns().TagId, in.CustomerTagIds)
		query = query.WhereIn("trade_order_item."+dao.OrderItem.Columns().BuyerStoreId, subQueryTag)
	}

	query = query.Group("trade_order_item." + dao.OrderItem.Columns().ProductId)
	errQuery := query.Scan(productList)
	if errQuery != nil {
		return out, errQuery
	}

	productIds := gdb.ListItemValuesUnique(productList, "ProductId")
	productIdsArray := gconv.Uint64s(productIds)

	//建立商品SPU与分组列表的映射关系
	groupMp, errGroup := service.ProductGroup().GetGroupMp(ctx, productIdsArray)
	if errGroup != nil {
		return nil, errGroup
	}
	//所有的分组汇总
	groupIds := []int64{}
	for _, pid := range productIdsArray {
		for _, groupIt := range groupMp[pid] {
			groupIds = append(groupIds, groupIt.GroupId)
		}
	}

	//获取商品分组树状结构
	groupInput := model.GroupTreeInput{
		StoreId: service.BizCtx().GetStoreId(ctx),
	}
	groupTree, errGet := service.ProductGroup().GetTree(ctx, &groupInput, 0)
	if errGet != nil {
		return out, errGet
	}

	//对于供应商的统计而言，只统计二级节点分组（用户定义的），所以需要对分组树状结构进行重组
	level2, errSrv2 := service.ProductGroup().GetProductGroupLevel2Tree(groupTree)
	if errSrv2 != nil {
		return nil, errSrv2
	}

	//对于给定的商品分组，返回分组对应的根分组映射（根分组即一级分类）
	groupIdRootMp, errGroupIdRootMp := service.ProductGroup().GetProductGroupRootMp(level2, groupIds)
	//groupIdRootMp, errGroupIdRootMp := service.ProductGroup().GetProductGroupRootMp(groupTree, groupIds)

	if errGroupIdRootMp != nil {
		return out, errGroupIdRootMp
	}

	rootOutMp := make(map[int64]*model.SellerOrderDashboardSpuGroupVo)
	rootProductsMp := make(map[int64][]uint64)

	//按照一级分类，进行聚类相加
	for _, product := range *productList {
		for _, group := range groupMp[product.ProductId] {
			if _, ok := rootOutMp[groupIdRootMp[group.GroupId]]; !ok {
				rootOutMp[groupIdRootMp[group.GroupId]] = &model.SellerOrderDashboardSpuGroupVo{
					GroupId: groupIdRootMp[group.GroupId],
					Amount:  product.Amount,
				}
				rootProductsMp[groupIdRootMp[group.GroupId]] = append(rootProductsMp[groupIdRootMp[group.GroupId]], product.ProductId)
			} else {
				//存在，即已经累加过了，不再重新计算。不存在，即没累加过，需要计入
				if !array.ContainsValue(rootProductsMp[groupIdRootMp[group.GroupId]], product.ProductId) {
					rootOutMp[groupIdRootMp[group.GroupId]].Amount = rootOutMp[groupIdRootMp[group.GroupId]].Amount + product.Amount
					rootProductsMp[groupIdRootMp[group.GroupId]] = append(rootProductsMp[groupIdRootMp[group.GroupId]], product.ProductId)
				}
			}
		}
	}

	//for _, root := range groupTree {
	for _, root := range level2 {
		if _, ok := rootOutMp[root.GroupId]; !ok {
			//*out = append(*out, &model.SellerOrderDashboardSpuGroupVo{
			//	GroupId:   root.GroupId,
			//	GroupName: root.GroupName,
			//	Amount:    0,
			//})
		} else {
			*out = append(*out, &model.SellerOrderDashboardSpuGroupVo{
				GroupId:   root.GroupId,
				GroupName: root.GroupName,
				Amount:    rootOutMp[root.GroupId].Amount,
			})
		}
	}

	return
}

// GetSellerSkuAmountDAO 获取商品Sku销售及其它相关数据、金额
func (s *sAnalyticsTrade) GetSellerSkuAmountDAO(ctx context.Context, in *model.SellerDashboardInput) (
	out *model.SellerDashboardSkuList, err error) {
	out = &model.SellerDashboardSkuList{}

	subQuery := dao.OrderBase.Ctx(ctx).
		Fields("trade_order_base."+dao.OrderBase.Columns().OrderId).
		InnerJoin("trade_order_info", "trade_order_base.order_id = trade_order_info.order_id").
		WhereIn("trade_order_base."+dao.OrderBase.Columns().StoreId, in.StoreId).
		WhereNot("trade_order_info."+dao.OrderInfo.Columns().OrderStateId, []uint{consts.ORDER_STATE_CANCEL}).
		WhereNot("trade_order_info."+dao.OrderInfo.Columns().OrderIsPaid, []uint{consts.ORDER_PAID_STATE_NO})

	query := dao.OrderItem.Ctx(ctx).
		Fields(
			"trade_order_item."+dao.OrderItem.Columns().ItemId,
			`SUM(trade_order_item.order_item_payment_amount) as item_sales_amount`,
			`SUM(trade_order_item.order_item_payment_amount - trade_order_item.item_cost_price) as item_profit_amount`,
			`SUM(trade_order_item.order_item_quantity) as sales_num`,
		).
		InnerJoin("pt_product_item", "trade_order_item.item_id = pt_product_item.item_id").
		WhereIn("trade_order_item."+dao.OrderItem.Columns().StoreId, in.StoreId).
		WhereGTE("trade_order_item."+dao.OrderItem.Columns().CreatedAt, in.StartTime).
		WhereLT("trade_order_item."+dao.OrderItem.Columns().CreatedAt, in.EndTime).
		WhereIn("trade_order_item."+dao.OrderItem.Columns().OrderId, subQuery).
		Group("trade_order_item." + dao.OrderItem.Columns().ItemId)

	query = query.Order("item_profit_amount", "desc") //按照毛利额排序（需求）
	errQuery := query.Scan(out)
	if errQuery != nil {
		return out, errQuery
	}

	return
}

// buildStoreIdCustomerMap 构建门店为主的客户金额映射（在门店统计场景下，覆盖销售金额、实收金额、利润、毛利等）
func (s *sAnalyticsTrade) buildStoreIdCustomerMap(in *model.SellerOrderDashboardOutput) map[uint]model.DashboardTotalCustomerCol {
	amountMap := make(map[uint]model.DashboardTotalCustomerCol)
	for _, it := range *in {
		if _, ok := amountMap[it.StoreId]; !ok {
			amountMap[it.StoreId] = model.DashboardTotalCustomerCol{}
		}
		amountMap[it.StoreId] = model.DashboardTotalCustomerCol{
			BuyerStoreId:        it.StoreId,
			Store:               it.Store,
			CustomerTags:        it.CustomerTags,
			CurrentRangeAmount:  it.Amount,
			CurrentRangePercent: it.Percent,
		}
	}
	return amountMap
}

// buildTagIdTagMap 构建客群为主的客群金额映射（在客群统计场景下，覆盖销售金额、实收金额、利润、毛利等）
func (s *sAnalyticsTrade) buildTagIdTagMap(in *model.SellerDashboardTagOutput) map[uint]model.DashboardTotalTagCol {
	amountMap := make(map[uint]model.DashboardTotalTagCol)
	for _, it := range *in {
		tagId := uint(it.TagId)
		if _, ok := amountMap[tagId]; !ok {
			amountMap[tagId] = model.DashboardTotalTagCol{}
		}
		amountMap[tagId] = model.DashboardTotalTagCol{
			CustomerTagId:       tagId,
			CustomerTag:         it.CustomerTag,
			CurrentRangeAmount:  it.Amount,
			CurrentRangePercent: it.Percent,
		}
	}
	return amountMap
}

// SortByCustomerAmount 定义一个函数来对 []*DashboardTotalCustomerCol 切片按照 CurrentRangeAmount 字段进行排序
func SortByCustomerAmount(slice []*model.DashboardTotalCustomerCol) {
	sort.Slice(slice, func(i, j int) bool {
		return slice[i].CurrentRangeAmount > slice[j].CurrentRangeAmount
	})
}

// GetSellerDashboardSalesAmountCustomer 获取经营流水（客户维度）
func (s *sAnalyticsTrade) GetSellerDashboardSalesAmountCustomer(ctx context.Context, in *model.SellerDashboardInput) (
	out *model.SellerDashboardSalesAmountCustomerOutput, err error) {
	out = &model.SellerDashboardSalesAmountCustomerOutput{
		SalesAmountDashboard: make([]*model.DashboardTotalCustomerCol, 0),
	}

	input := &model.SellerDashboardInput{}
	errInput := gconv.Scan(in, input)
	if errInput != nil {
		return out, errInput
	}

	timePeriod, errTimePeriod := s.GetTimeRangeByTimeType(&model.DashBoardTimeRangeInput{TimeRange: in.TimeRange, TimeRangeType: in.TimeRangeType})
	if errTimePeriod != nil {
		return out, errTimePeriod
	}

	//当前周期销售流水
	input.StartTime = timePeriod.CurrentStartTime
	input.EndTime = timePeriod.CurrentEndTime
	salesAmountCurrent, errSalesAmountCurrent := s.CalculateSalesAmountTotalCustomerDao(ctx, input)
	if errSalesAmountCurrent != nil {
		return out, errSalesAmountCurrent
	}
	salesAmountStoreIdCurrentMp := s.buildStoreIdCustomerMap(salesAmountCurrent)

	//上个周期销售流水
	input.StartTime = timePeriod.PreviousStartTime
	input.EndTime = timePeriod.PreviousEndTime
	salesAmountPrevious, errSalesAmountPrevious := s.CalculateSalesAmountTotalCustomerDao(ctx, input)
	if errSalesAmountPrevious != nil {
		return out, errSalesAmountPrevious
	}
	salesAmountStoreIdPreviousMp := s.buildStoreIdCustomerMap(salesAmountPrevious)

	//去年同期销售流水
	input.StartTime = timePeriod.LastYearStartTime
	input.EndTime = timePeriod.LastYearEndTime
	salesAmountLastYear, errSalesAmountLastYear := s.CalculateSalesAmountTotalCustomerDao(ctx, input)
	if errSalesAmountLastYear != nil {
		return out, errSalesAmountLastYear
	}
	salesAmountStoreIdLastYearMp := s.buildStoreIdCustomerMap(salesAmountLastYear)

	//全周期销售流水（去年同期的起始时间，到当前周期的结束时间）
	input.StartTime = timePeriod.LastYearStartTime
	input.EndTime = timePeriod.CurrentEndTime
	salesAmountMax, errSalesAmountMax := s.CalculateSalesAmountTotalCustomerDao(ctx, input)
	if errSalesAmountMax != nil {
		return out, errSalesAmountMax
	}
	if len(*salesAmountMax) > 0 {
		for _, item := range *salesAmountMax {
			out.SalesAmountDashboard = append(out.SalesAmountDashboard, &model.DashboardTotalCustomerCol{
				BuyerStoreId:             item.StoreId,
				Store:                    item.Store,
				CustomerTags:             item.CustomerTags,
				CurrentRangeAmount:       salesAmountStoreIdCurrentMp[item.StoreId].CurrentRangeAmount,
				CurrentRangePercent:      salesAmountStoreIdCurrentMp[item.StoreId].CurrentRangePercent,
				PreviousRangeAmount:      salesAmountStoreIdPreviousMp[item.StoreId].CurrentRangeAmount,
				PreviousRangePercent:     salesAmountStoreIdPreviousMp[item.StoreId].CurrentRangePercent,
				LastYearSameRangeAmount:  salesAmountStoreIdLastYearMp[item.StoreId].CurrentRangeAmount,
				LastYearSameRangePercent: salesAmountStoreIdLastYearMp[item.StoreId].CurrentRangePercent,
			})
		}
	}

	//统一计算，同比和环比
	dashboards := make([]DashboardGrowth, 0, len(out.SalesAmountDashboard))
	errScan := gconv.Scan(out.SalesAmountDashboard, &dashboards)
	if errScan != nil {
		return out, errScan
	}
	dashboards = CalculateGrowthRates(dashboards)
	errScan = gconv.Scan(dashboards, &out.SalesAmountDashboard)
	if errScan != nil {
		return out, errScan
	}
	//总额计算，总同比和总环比
	out.SalesAmountSum = CalculateGrowthAndSum(dashboards)

	//排序
	SortByCustomerAmount(out.SalesAmountDashboard)

	return
}

// GetSellerDashboardRealAmountCustomer 获取实际收入（客户维度）
func (s *sAnalyticsTrade) GetSellerDashboardRealAmountCustomer(ctx context.Context, in *model.SellerDashboardInput) (
	out *model.SellerDashboardRealAmountCustomerOutput, err error) {
	out = &model.SellerDashboardRealAmountCustomerOutput{
		RealAmountDashboard: make([]*model.DashboardTotalCustomerCol, 0),
	}

	input := &model.SellerDashboardInput{}
	errInput := gconv.Scan(in, input)
	if errInput != nil {
		return out, errInput
	}

	timePeriod, errTimePeriod := s.GetTimeRangeByTimeType(&model.DashBoardTimeRangeInput{TimeRange: in.TimeRange, TimeRangeType: in.TimeRangeType})
	if errTimePeriod != nil {
		return out, errTimePeriod
	}

	//当前周期实际收入
	input.StartTime = timePeriod.CurrentStartTime
	input.EndTime = timePeriod.CurrentEndTime
	realAmountCurrent, errRealAmountCurrent := s.CalculateRealAmountTotalCustomerDao(ctx, input)
	if errRealAmountCurrent != nil {
		return out, errRealAmountCurrent
	}
	realAmountStoreIdCurrentMp := s.buildStoreIdCustomerMap(realAmountCurrent)

	//上个周期实际收入
	input.StartTime = timePeriod.PreviousStartTime
	input.EndTime = timePeriod.PreviousEndTime
	realAmountPrevious, errRealAmountPrevious := s.CalculateRealAmountTotalCustomerDao(ctx, input)
	if errRealAmountPrevious != nil {
		return out, errRealAmountPrevious
	}
	realAmountStoreIdPreviousMp := s.buildStoreIdCustomerMap(realAmountPrevious)

	//去年同期实际收入
	input.StartTime = timePeriod.LastYearStartTime
	input.EndTime = timePeriod.LastYearEndTime
	realAmountLastYear, errRealAmountLastYear := s.CalculateRealAmountTotalCustomerDao(ctx, input)
	if errRealAmountLastYear != nil {
		return out, errRealAmountLastYear
	}
	realAmountStoreIdLastYearMp := s.buildStoreIdCustomerMap(realAmountLastYear)

	//全周期实际收入（去年同期的起始时间，到当前周期的结束时间）
	input.StartTime = timePeriod.LastYearStartTime
	input.EndTime = timePeriod.CurrentEndTime
	realAmountMax, errRealAmountMax := s.CalculateRealAmountTotalCustomerDao(ctx, input)
	if errRealAmountMax != nil {
		return out, errRealAmountMax
	}
	//实收跟其它数据可能存在延迟，统计周期内，出现没有数据，则以该段实际的销售数据，进行排版
	if realAmountMax == nil || len(*realAmountMax) <= 0 {
		realAmountMax, errRealAmountMax = s.CalculateSalesAmountTotalCustomerDao(ctx, input)
		if errRealAmountMax != nil {
			return out, errRealAmountMax
		}
	}
	if len(*realAmountMax) > 0 {
		for _, item := range *realAmountMax {
			out.RealAmountDashboard = append(out.RealAmountDashboard, &model.DashboardTotalCustomerCol{
				BuyerStoreId:             item.StoreId,
				Store:                    item.Store,
				CustomerTags:             item.CustomerTags,
				CurrentRangeAmount:       realAmountStoreIdCurrentMp[item.StoreId].CurrentRangeAmount,
				CurrentRangePercent:      realAmountStoreIdCurrentMp[item.StoreId].CurrentRangePercent,
				PreviousRangeAmount:      realAmountStoreIdPreviousMp[item.StoreId].CurrentRangeAmount,
				PreviousRangePercent:     realAmountStoreIdPreviousMp[item.StoreId].CurrentRangePercent,
				LastYearSameRangeAmount:  realAmountStoreIdLastYearMp[item.StoreId].CurrentRangeAmount,
				LastYearSameRangePercent: realAmountStoreIdLastYearMp[item.StoreId].CurrentRangePercent,
			})
		}
	}

	//统一计算，同比和环比
	dashboards := make([]DashboardGrowth, 0, len(out.RealAmountDashboard))
	errScan := gconv.Scan(out.RealAmountDashboard, &dashboards)
	if errScan != nil {
		return out, errScan
	}
	dashboards = CalculateGrowthRates(dashboards)
	errScan = gconv.Scan(dashboards, &out.RealAmountDashboard)
	if errScan != nil {
		return out, errScan
	}
	//总额计算，总同比和总环比
	out.RealAmountSum = CalculateGrowthAndSum(dashboards)

	//排序
	SortByCustomerAmount(out.RealAmountDashboard)

	return
}

// GetSellerDashboardTotalCustomer 获取整体经营数据（客户维度）
func (s *sAnalyticsTrade) GetSellerDashboardTotalCustomer(ctx context.Context, in *model.SellerDashboardInput) (
	out *model.SellerDashboardTotalCustomerOutput, err error) {
	out = &model.SellerDashboardTotalCustomerOutput{}

	//获取经营流水数据看板
	salesAmountCustomer, errSalesAmountCustomer := s.GetSellerDashboardSalesAmountCustomer(ctx, in)
	if errSalesAmountCustomer != nil {
		return out, errSalesAmountCustomer
	}
	if salesAmountCustomer != nil {
		errScan := gconv.Scan(&salesAmountCustomer.SalesAmountDashboard, &out.SalesAmountDashboard)
		if errScan != nil {
			return out, errScan
		}
		errScan = gconv.Scan(&salesAmountCustomer.SalesAmountSum, &out.SalesAmountSum)
		if errScan != nil {
			return out, errScan
		}
	}

	//获取实际收入数据看板
	realAmountCustomer, errRealAmountCustomer := s.GetSellerDashboardRealAmountCustomer(ctx, in)
	if errRealAmountCustomer != nil {
		return out, errRealAmountCustomer
	}
	if realAmountCustomer != nil {
		errScan := gconv.Scan(&realAmountCustomer.RealAmountDashboard, &out.RealAmountDashboard)
		if errScan != nil {
			return out, errScan
		}
		errScan = gconv.Scan(&realAmountCustomer.RealAmountSum, &out.RealAmountSum)
		if errScan != nil {
			return out, errScan
		}
	}

	//获取成本数据看板
	costAmountTag, errCostAmountTag := s.GetSellerDashboardCostAmountCustomer(ctx, in)
	if errCostAmountTag != nil {
		return out, errCostAmountTag
	}
	if costAmountTag != nil {
		errScan := gconv.Scan(&costAmountTag.CostAmountDashboard, &out.CostAmountDashboard)
		if errScan != nil {
			return out, errScan
		}
		errScan = gconv.Scan(&costAmountTag.CostAmountSum, &out.CostAmountSum)
		if errScan != nil {
			return out, errScan
		}
	}

	//获取毛利数据看板
	profitAmountTag, errProfitAmountTag := s.GetSellerDashboardProfitAmountCustomer(ctx, in)
	if errProfitAmountTag != nil {
		return out, errProfitAmountTag
	}
	if profitAmountTag != nil {
		errScan := gconv.Scan(&profitAmountTag.ProfitAmountDashboard, &out.ProfitAmountDashboard)
		if errScan != nil {
			return out, errScan
		}
		errScan = gconv.Scan(&profitAmountTag.ProfitAmountSum, &out.ProfitAmountSum)
		if errScan != nil {
			return out, errScan
		}
	}

	return
}

// SortByTagAmount 定义一个函数来对 []*SellerDashboardTagVo 切片按照 Amount 字段进行排序
func SortByTagAmount(slice []*model.SellerDashboardTagVo) {
	sort.Slice(slice, func(i, j int) bool {
		return slice[i].Amount > slice[j].Amount
	})
}

// GetSellerSalesAmountTotalTag 获取营业收入、营业流水(客群维度)
func (s *sAnalyticsTrade) GetSellerSalesAmountTotalTag(ctx context.Context, in *model.SellerDashboardInput) (
	out *model.SellerDashboardTagOutput, err error) {
	out = &model.SellerDashboardTagOutput{}

	customer, errOut := s.CalculateSalesAmountTotalCustomerDao(ctx, in)
	if errOut != nil {
		return out, errOut
	}

	//门店是独立的，总销售额以门店的金额相加，就不会计重
	totalAmount := float64(0)

	// 按照客群聚合
	tagAmountMp := make(map[int64]*model.SellerDashboardTagVo, 0)

	for i := range *customer {
		if len((*customer)[i].CustomerTags) == 0 {
			if _, ok := tagAmountMp[0]; !ok {
				tagAmountMp[0] = &model.SellerDashboardTagVo{}
			}
			// 无标签的客群，标记为0
			tagAmountMp[0].Amount = tagAmountMp[0].Amount + (*customer)[i].Amount
			tagAmountMp[0].TagId = 0
		} else {
			for _, tag := range (*customer)[i].CustomerTags {
				if _, ok := tagAmountMp[tag.TagId]; !ok {
					tagAmountMp[tag.TagId] = &model.SellerDashboardTagVo{}
				}
				tagAmountMp[tag.TagId].Amount = tagAmountMp[tag.TagId].Amount + (*customer)[i].Amount
				tagAmountMp[tag.TagId].TagId = tag.TagId
			}
		}
		totalAmount = totalAmount + (*customer)[i].Amount
	}

	percent := float64(0)

	for _, item := range tagAmountMp {
		if totalAmount > 0 {
			percent = item.Amount / totalAmount * 100
		}
		if in.CustomerTagIds == nil {
			*out = append(*out, &model.SellerDashboardTagVo{
				TagId:   item.TagId,
				Amount:  item.Amount,
				Percent: percent,
			})
		} else {
			if array.ContainsValue(in.CustomerTagIds, uint64(item.TagId)) {
				*out = append(*out, &model.SellerDashboardTagVo{
					TagId:   item.TagId,
					Amount:  item.Amount,
					Percent: percent,
				})
			}
		}
	}

	tagIds := gdb.ListItemValuesUnique(out, "TagId")
	err = dao.StoreTag.Ctx(ctx).
		WhereIn(dao.StoreTag.Columns().TagId, tagIds).
		Limit(len(tagIds)).
		ScanList(out, "CustomerTag", "TagId")
	if err != nil {
		return out, err
	}

	// 排序
	SortByTagAmount(*out)

	return
}

// GetSellerSalesAmountTotalCustomerTag 获取营业收入、营业流水(客群+客户维度)
func (s *sAnalyticsTrade) GetSellerSalesAmountTotalCustomerTag(ctx context.Context, in *model.SellerDashboardInput) (
	out *model.SellerDashboardCustomerTagOutput, err error) {
	out = &model.SellerDashboardCustomerTagOutput{}

	// 获取客群
	tag, errTag := s.GetSellerSalesAmountTotalTag(ctx, in)
	if errTag != nil {
		return out, errTag
	}
	// 获取客户
	customer, errCustomer := s.CalculateSalesAmountTotalCustomerDao(ctx, in)
	if errCustomer != nil {
		return out, errCustomer
	}
	//建立客群+客户Map
	tagIdMp := make(map[int64][]*model.SellerOrderDashboardVo, 0)
	for _, item := range *customer {
		if len(item.CustomerTags) > 0 {
			for _, itTag := range item.CustomerTags {
				if _, ok := tagIdMp[itTag.TagId]; !ok {
					tagIdMp[itTag.TagId] = make([]*model.SellerOrderDashboardVo, 0)
				}
				tagIdMp[itTag.TagId] = append(tagIdMp[itTag.TagId], item)
			}
		} else {
			if _, ok := tagIdMp[0]; !ok {
				tagIdMp[0] = make([]*model.SellerOrderDashboardVo, 0)
			}
			tagIdMp[0] = append(tagIdMp[0], item)
		}
	}

	for _, item := range *tag {
		*out = append(*out, &model.SellerDashboardCustomerTagVo{
			TagId:        item.TagId,
			CustomerTag:  item.CustomerTag,
			Amount:       item.Amount,
			Percent:      item.Percent,
			CustomerRows: tagIdMp[item.TagId],
		})
	}

	return
}

// GetSellerRealAmountTotalTag 获取实收金额(客群维度)
func (s *sAnalyticsTrade) GetSellerRealAmountTotalTag(ctx context.Context, in *model.SellerDashboardInput) (
	out *model.SellerDashboardTagOutput, err error) {
	out = &model.SellerDashboardTagOutput{}

	customer, errOut := s.CalculateRealAmountTotalCustomerDao(ctx, in)
	if errOut != nil {
		return out, errOut
	}

	//门店是独立的，总销售额以门店的金额相加，就不会计重
	totalAmount := float64(0)

	// 按照客群聚合
	tagAmountMp := make(map[int64]*model.SellerDashboardTagVo, 0)

	for i := range *customer {
		if len((*customer)[i].CustomerTags) == 0 {
			if _, ok := tagAmountMp[0]; !ok {
				tagAmountMp[0] = &model.SellerDashboardTagVo{}
			}
			// 无标签的客群，标记为0
			tagAmountMp[0].Amount = tagAmountMp[0].Amount + (*customer)[i].Amount
			tagAmountMp[0].TagId = 0
		} else {
			for _, tag := range (*customer)[i].CustomerTags {
				if _, ok := tagAmountMp[tag.TagId]; !ok {
					tagAmountMp[tag.TagId] = &model.SellerDashboardTagVo{}
				}
				tagAmountMp[tag.TagId].Amount = tagAmountMp[tag.TagId].Amount + (*customer)[i].Amount
				tagAmountMp[tag.TagId].TagId = tag.TagId
			}
		}
		totalAmount = totalAmount + (*customer)[i].Amount
	}

	percent := float64(0)

	for _, item := range tagAmountMp {
		if totalAmount > 0 {
			percent = item.Amount / totalAmount * 100
		}
		if in.CustomerTagIds == nil {
			*out = append(*out, &model.SellerDashboardTagVo{
				TagId:   item.TagId,
				Amount:  item.Amount,
				Percent: percent,
			})
		} else {
			if array.ContainsValue(in.CustomerTagIds, uint64(item.TagId)) {
				*out = append(*out, &model.SellerDashboardTagVo{
					TagId:   item.TagId,
					Amount:  item.Amount,
					Percent: percent,
				})
			}
		}
	}

	tagIds := gdb.ListItemValuesUnique(out, "TagId")
	err = dao.StoreTag.Ctx(ctx).
		WhereIn(dao.StoreTag.Columns().TagId, tagIds).
		Limit(len(tagIds)).
		ScanList(out, "CustomerTag", "TagId")
	if err != nil {
		return out, err
	}

	// 排序
	SortByTagAmount(*out)

	return
}

// GetSellerDashboardSalesAmountTag 获取经营流水（客群维度）
func (s *sAnalyticsTrade) GetSellerDashboardSalesAmountTag(ctx context.Context, in *model.SellerDashboardInput) (
	out *model.SellerDashboardSalesAmountTagOutput, err error) {
	out = &model.SellerDashboardSalesAmountTagOutput{
		SalesAmountDashboard: make([]*model.DashboardTotalTagCol, 0),
	}

	input := &model.SellerDashboardInput{}
	errInput := gconv.Scan(in, input)
	if errInput != nil {
		return out, errInput
	}

	timePeriod, errTimePeriod := s.GetTimeRangeByTimeType(&model.DashBoardTimeRangeInput{TimeRange: in.TimeRange, TimeRangeType: in.TimeRangeType})
	if errTimePeriod != nil {
		return out, errTimePeriod
	}

	//当前周期销售流水
	input.StartTime = timePeriod.CurrentStartTime
	input.EndTime = timePeriod.CurrentEndTime
	salesAmountCurrent, errSalesAmountCurrent := s.GetSellerSalesAmountTotalTag(ctx, input)
	if errSalesAmountCurrent != nil {
		return out, errSalesAmountCurrent
	}
	salesAmountTagIdCurrentMp := s.buildTagIdTagMap(salesAmountCurrent)

	//上个周期销售流水
	input.StartTime = timePeriod.PreviousStartTime
	input.EndTime = timePeriod.PreviousEndTime
	salesAmountPrevious, errSalesAmountPrevious := s.GetSellerSalesAmountTotalTag(ctx, input)
	if errSalesAmountPrevious != nil {
		return out, errSalesAmountPrevious
	}
	salesAmountTagIdPreviousMp := s.buildTagIdTagMap(salesAmountPrevious)

	//去年同期销售流水
	input.StartTime = timePeriod.LastYearStartTime
	input.EndTime = timePeriod.LastYearEndTime
	salesAmountLastYear, errSalesAmountLastYear := s.GetSellerSalesAmountTotalTag(ctx, input)
	if errSalesAmountLastYear != nil {
		return out, errSalesAmountLastYear
	}
	salesAmountTagIdLastYearMp := s.buildTagIdTagMap(salesAmountLastYear)

	//全周期销售流水（去年同期的起始时间，到当前周期的结束时间）
	input.StartTime = timePeriod.LastYearStartTime
	input.EndTime = timePeriod.CurrentEndTime
	salesAmountMax, errSalesAmountMax := s.GetSellerSalesAmountTotalTag(ctx, input)
	if errSalesAmountMax != nil {
		return out, errSalesAmountMax
	}
	if len(*salesAmountMax) > 0 {
		for _, item := range *salesAmountMax {
			customerTag := &entity.StoreTag{
				TagId:   0,
				TagName: "其它",
			}
			tagId := uint(item.TagId)
			if tagId != 0 {
				customerTag = item.CustomerTag
			}
			out.SalesAmountDashboard = append(out.SalesAmountDashboard, &model.DashboardTotalTagCol{
				CustomerTagId:            tagId,
				CustomerTag:              customerTag,
				CurrentRangeAmount:       salesAmountTagIdCurrentMp[tagId].CurrentRangeAmount,
				CurrentRangePercent:      salesAmountTagIdCurrentMp[tagId].CurrentRangePercent,
				PreviousRangeAmount:      salesAmountTagIdPreviousMp[tagId].CurrentRangeAmount,
				PreviousRangePercent:     salesAmountTagIdPreviousMp[tagId].CurrentRangePercent,
				LastYearSameRangeAmount:  salesAmountTagIdLastYearMp[tagId].CurrentRangeAmount,
				LastYearSameRangePercent: salesAmountTagIdLastYearMp[tagId].CurrentRangePercent,
			})
		}
	}

	//统一计算，同比和环比
	dashboards := make([]DashboardGrowth, 0, len(out.SalesAmountDashboard))
	errScan := gconv.Scan(out.SalesAmountDashboard, &dashboards)
	if errScan != nil {
		return out, errScan
	}
	dashboards = CalculateGrowthRates(dashboards)
	errScan = gconv.Scan(dashboards, &out.SalesAmountDashboard)
	if errScan != nil {
		return out, errScan
	}
	//总额计算，总同比和总环比
	out.SalesAmountSum = CalculateGrowthAndSum(dashboards)

	return
}

// GetSellerDashboardRealAmountTag 获取实际收入（客群维度）
func (s *sAnalyticsTrade) GetSellerDashboardRealAmountTag(ctx context.Context, in *model.SellerDashboardInput) (
	out *model.SellerDashboardRealAmountTagOutput, err error) {
	out = &model.SellerDashboardRealAmountTagOutput{
		RealAmountDashboard: make([]*model.DashboardTotalTagCol, 0),
	}

	input := &model.SellerDashboardInput{}
	errInput := gconv.Scan(in, input)
	if errInput != nil {
		return out, errInput
	}

	timePeriod, errTimePeriod := s.GetTimeRangeByTimeType(&model.DashBoardTimeRangeInput{TimeRange: in.TimeRange, TimeRangeType: in.TimeRangeType})
	if errTimePeriod != nil {
		return out, errTimePeriod
	}

	//当前周期实际收入
	input.StartTime = timePeriod.CurrentStartTime
	input.EndTime = timePeriod.CurrentEndTime
	realAmountCurrent, errRealAmountCurrent := s.GetSellerRealAmountTotalTag(ctx, input)
	if errRealAmountCurrent != nil {
		return out, errRealAmountCurrent
	}
	realAmountTagIdCurrentMp := s.buildTagIdTagMap(realAmountCurrent)

	//上个周期实际收入
	input.StartTime = timePeriod.PreviousStartTime
	input.EndTime = timePeriod.PreviousEndTime
	realAmountPrevious, errRealAmountPrevious := s.GetSellerRealAmountTotalTag(ctx, input)
	if errRealAmountPrevious != nil {
		return out, errRealAmountPrevious
	}
	realAmountTagIdPreviousMp := s.buildTagIdTagMap(realAmountPrevious)

	//去年同期实际收入
	input.StartTime = timePeriod.LastYearStartTime
	input.EndTime = timePeriod.LastYearEndTime
	realAmountLastYear, errRealAmountLastYear := s.GetSellerRealAmountTotalTag(ctx, input)
	if errRealAmountLastYear != nil {
		return out, errRealAmountLastYear
	}
	realAmountTagIdLastYearMp := s.buildTagIdTagMap(realAmountLastYear)

	//全周期实际收入（去年同期的起始时间，到当前周期的结束时间）
	input.StartTime = timePeriod.LastYearStartTime
	input.EndTime = timePeriod.CurrentEndTime
	realAmountMax, errRealAmountMax := s.GetSellerRealAmountTotalTag(ctx, input)
	//实收跟其它数据可能存在延迟，统计周期内，出现没有数据，则以该段实际的销售数据，进行排版
	if realAmountMax == nil || len(*realAmountMax) <= 0 {
		realAmountMax, errRealAmountMax = s.GetSellerSalesAmountTotalTag(ctx, input)
		if errRealAmountMax != nil {
			return out, errRealAmountMax
		}
	}
	if errRealAmountMax != nil {
		return out, errRealAmountMax
	}
	if len(*realAmountMax) > 0 {
		for _, item := range *realAmountMax {
			customerTag := &entity.StoreTag{
				TagId:   0,
				TagName: "其它",
			}
			tagId := uint(item.TagId)
			if tagId != 0 {
				customerTag = item.CustomerTag
			}
			out.RealAmountDashboard = append(out.RealAmountDashboard, &model.DashboardTotalTagCol{
				CustomerTagId:            tagId,
				CustomerTag:              customerTag,
				CurrentRangeAmount:       realAmountTagIdCurrentMp[tagId].CurrentRangeAmount,
				CurrentRangePercent:      realAmountTagIdCurrentMp[tagId].CurrentRangePercent,
				PreviousRangeAmount:      realAmountTagIdPreviousMp[tagId].CurrentRangeAmount,
				PreviousRangePercent:     realAmountTagIdPreviousMp[tagId].CurrentRangePercent,
				LastYearSameRangeAmount:  realAmountTagIdLastYearMp[tagId].CurrentRangeAmount,
				LastYearSameRangePercent: realAmountTagIdLastYearMp[tagId].CurrentRangePercent,
			})
		}
	}

	//统一计算，同比和环比
	dashboards := make([]DashboardGrowth, 0, len(out.RealAmountDashboard))
	errScan := gconv.Scan(out.RealAmountDashboard, &dashboards)
	if errScan != nil {
		return out, errScan
	}
	dashboards = CalculateGrowthRates(dashboards)
	errScan = gconv.Scan(dashboards, &out.RealAmountDashboard)
	if errScan != nil {
		return out, errScan
	}
	//总额计算，总同比和总环比
	out.RealAmountSum = CalculateGrowthAndSum(dashboards)

	return
}

// GetSellerDashboardTotalTag 获取整体经营数据（客群维度）
func (s *sAnalyticsTrade) GetSellerDashboardTotalTag(ctx context.Context, in *model.SellerDashboardInput) (
	out *model.SellerDashboardTotalTagOutput, err error) {
	out = &model.SellerDashboardTotalTagOutput{}

	//获取经营流水数据看板
	salesAmountTag, errSalesAmountTag := s.GetSellerDashboardSalesAmountTag(ctx, in)
	if errSalesAmountTag != nil {
		return out, errSalesAmountTag
	}
	if salesAmountTag != nil {
		errScan := gconv.Scan(&salesAmountTag.SalesAmountDashboard, &out.SalesAmountDashboard)
		if errScan != nil {
			return out, errScan
		}
	}

	//获取实际收入数据看板
	realAmountTag, errRealAmountTag := s.GetSellerDashboardRealAmountTag(ctx, in)
	if errRealAmountTag != nil {
		return out, errRealAmountTag
	}
	if realAmountTag != nil {
		errScan := gconv.Scan(&realAmountTag.RealAmountDashboard, &out.RealAmountDashboard)
		if errScan != nil {
			return out, errScan
		}
	}

	//获取成本数据看板
	costAmountTag, errCostAmountTag := s.GetSellerDashboardCostAmountTag(ctx, in)
	if errCostAmountTag != nil {
		return out, errCostAmountTag
	}
	if costAmountTag != nil {
		errScan := gconv.Scan(&costAmountTag.CostAmountDashboard, &out.CostAmountDashboard)
		if errScan != nil {
			return out, errScan
		}
	}

	//获取毛利数据看板
	profitAmountTag, errProfitAmountTag := s.GetSellerDashboardProfitAmountTag(ctx, in)
	if errProfitAmountTag != nil {
		return out, errProfitAmountTag
	}
	if profitAmountTag != nil {
		errScan := gconv.Scan(&profitAmountTag.ProfitAmountDashboard, &out.ProfitAmountDashboard)
		if errScan != nil {
			return out, errScan
		}
	}

	//总额
	amountTotal, errAmountTotal := s.GetSellerDashboardTotalCustomer(ctx, in)
	if errAmountTotal != nil {
		return out, errAmountTotal
	}
	out.SalesAmountSum = amountTotal.SalesAmountSum
	out.RealAmountSum = amountTotal.RealAmountSum
	out.CostAmountSum = amountTotal.CostAmountSum
	out.ProfitAmountSum = amountTotal.ProfitAmountSum

	return
}

// GetSellerDashboardSalesAmountCustomerTag 获取经营流水（客群+客户维度）
func (s *sAnalyticsTrade) GetSellerDashboardSalesAmountCustomerTag(ctx context.Context, in *model.SellerDashboardInput) (
	out *model.SellerDashboardSalesAmountCustomerTagOutput, err error) {
	out = &model.SellerDashboardSalesAmountCustomerTagOutput{
		SalesAmountDashboard: make([]*model.DashboardTotalCustomerTagCol, 0),
	}

	//获取客群统计信息
	totalTag, errTag := s.GetSellerDashboardSalesAmountTag(ctx, in)
	if errTag != nil {
		return out, errTag
	}

	tagMp := make(map[int64]*entity.StoreTag, 0)
	tagSumMp := make(map[int64]*model.DashboardTotalTagCol, 0)
	for _, item := range totalTag.SalesAmountDashboard {
		if _, ok := tagMp[int64(item.CustomerTagId)]; !ok {
			tagMp[int64(item.CustomerTagId)] = &entity.StoreTag{}
			tagSumMp[int64(item.CustomerTagId)] = &model.DashboardTotalTagCol{}
		}
		tagMp[int64(item.CustomerTagId)] = item.CustomerTag
		tagSumMp[int64(item.CustomerTagId)] = item
	}

	tagIds := gdb.ListItemValuesUnique(totalTag.SalesAmountDashboard, "CustomerTagId")
	tagIdsArray := gconv.Int64s(tagIds)

	//获取客户统计信息
	totalCustomer, errCustomer := s.GetSellerDashboardSalesAmountCustomer(ctx, in)
	if errCustomer != nil {
		return out, errCustomer
	}

	salesMp := make(map[uint]*model.DashboardTotalCustomerVo, 0)
	for _, item := range totalCustomer.SalesAmountDashboard {
		if _, ok := salesMp[item.BuyerStoreId]; !ok {
			salesMp[item.BuyerStoreId] = &model.DashboardTotalCustomerVo{}
		}
		errScan := gconv.Scan(item, salesMp[item.BuyerStoreId])
		if errScan != nil {
			return out, errScan
		}
	}

	salesTagMp := make(map[int64][]*model.DashboardTotalCustomerVo, 0)
	for _, item := range totalCustomer.SalesAmountDashboard {
		if len(item.CustomerTags) > 0 {
			for _, it := range item.CustomerTags {
				if _, ok := salesTagMp[it.TagId]; !ok {
					salesTagMp[it.TagId] = make([]*model.DashboardTotalCustomerVo, 0)
				}
				salesTagMp[it.TagId] = append(salesTagMp[it.TagId], item)
			}
		} else {
			//无标签的客户
			if _, ok := salesTagMp[0]; !ok {
				salesTagMp[0] = make([]*model.DashboardTotalCustomerVo, 0)
			}
			salesTagMp[0] = append(salesTagMp[0], item)
		}
	}

	for _, item := range tagIdsArray {
		out.SalesAmountDashboard = append(out.SalesAmountDashboard, &model.DashboardTotalCustomerTagCol{
			CustomerTagId:            uint(item),
			CustomerTag:              tagMp[item],
			CustomerRows:             salesTagMp[item],
			CurrentRangeAmount:       tagSumMp[item].CurrentRangeAmount,
			CurrentRangePercent:      tagSumMp[item].CurrentRangePercent,
			PreviousRangeAmount:      tagSumMp[item].PreviousRangeAmount,
			PreviousRangePercent:     tagSumMp[item].PreviousRangePercent,
			LastYearSameRangeAmount:  tagSumMp[item].LastYearSameRangeAmount,
			LastYearSameRangePercent: tagSumMp[item].LastYearSameRangePercent,
			YearOverYearGrowthRate:   tagSumMp[item].YearOverYearGrowthRate,
			SequentialGrowthRate:     tagSumMp[item].SequentialGrowthRate,
		})
	}

	//总额计算，总同比和总环比
	errScan := gconv.Scan(totalTag.SalesAmountSum, &out.SalesAmountSum)
	if errScan != nil {
		return out, errScan
	}

	return
}

// GetSellerDashboardRealAmountCustomerTag 获取实际收入（客群+客户维度）
func (s *sAnalyticsTrade) GetSellerDashboardRealAmountCustomerTag(ctx context.Context, in *model.SellerDashboardInput) (
	out *model.SellerDashboardRealAmountCustomerTagOutput, err error) {
	out = &model.SellerDashboardRealAmountCustomerTagOutput{
		RealAmountDashboard: make([]*model.DashboardTotalCustomerTagCol, 0),
	}

	//获取客群统计信息
	totalTag, errTag := s.GetSellerDashboardRealAmountTag(ctx, in)
	if errTag != nil {
		return out, errTag
	}

	tagMp := make(map[int64]*entity.StoreTag, 0)
	tagSumMp := make(map[int64]*model.DashboardTotalTagCol, 0)
	for _, item := range totalTag.RealAmountDashboard {
		if _, ok := tagMp[int64(item.CustomerTagId)]; !ok {
			tagMp[int64(item.CustomerTagId)] = &entity.StoreTag{}
			tagSumMp[int64(item.CustomerTagId)] = &model.DashboardTotalTagCol{}
		}
		tagMp[int64(item.CustomerTagId)] = item.CustomerTag
		tagSumMp[int64(item.CustomerTagId)] = item
	}

	tagIds := gdb.ListItemValuesUnique(totalTag.RealAmountDashboard, "CustomerTagId")
	tagIdsArray := gconv.Int64s(tagIds)

	//获取客户统计信息
	totalCustomer, errCustomer := s.GetSellerDashboardRealAmountCustomer(ctx, in)
	if errCustomer != nil {
		return out, errCustomer
	}

	salesMp := make(map[uint]*model.DashboardTotalCustomerVo, 0)
	for _, item := range totalCustomer.RealAmountDashboard {
		if _, ok := salesMp[item.BuyerStoreId]; !ok {
			salesMp[item.BuyerStoreId] = &model.DashboardTotalCustomerVo{}
		}
		errScan := gconv.Scan(item, salesMp[item.BuyerStoreId])
		if errScan != nil {
			return out, errScan
		}
	}

	salesTagMp := make(map[int64][]*model.DashboardTotalCustomerVo, 0)
	for _, item := range totalCustomer.RealAmountDashboard {
		if len(item.CustomerTags) > 0 {
			for _, it := range item.CustomerTags {
				if _, ok := salesTagMp[it.TagId]; !ok {
					salesTagMp[it.TagId] = make([]*model.DashboardTotalCustomerVo, 0)
				}
				salesTagMp[it.TagId] = append(salesTagMp[it.TagId], item)
			}
		} else {
			//无标签的客户
			if _, ok := salesTagMp[0]; !ok {
				salesTagMp[0] = make([]*model.DashboardTotalCustomerVo, 0)
			}
			salesTagMp[0] = append(salesTagMp[0], item)
		}
	}

	for _, item := range tagIdsArray {
		out.RealAmountDashboard = append(out.RealAmountDashboard, &model.DashboardTotalCustomerTagCol{
			CustomerTagId:            uint(item),
			CustomerTag:              tagMp[item],
			CustomerRows:             salesTagMp[item],
			CurrentRangeAmount:       tagSumMp[item].CurrentRangeAmount,
			CurrentRangePercent:      tagSumMp[item].CurrentRangePercent,
			PreviousRangeAmount:      tagSumMp[item].PreviousRangeAmount,
			PreviousRangePercent:     tagSumMp[item].PreviousRangePercent,
			LastYearSameRangeAmount:  tagSumMp[item].LastYearSameRangeAmount,
			LastYearSameRangePercent: tagSumMp[item].LastYearSameRangePercent,
			YearOverYearGrowthRate:   tagSumMp[item].YearOverYearGrowthRate,
			SequentialGrowthRate:     tagSumMp[item].SequentialGrowthRate,
		})
	}

	//总额计算，总同比和总环比
	errScan := gconv.Scan(totalTag.RealAmountSum, &out.RealAmountSum)
	if errScan != nil {
		return out, errScan
	}

	return
}

// GetSellerDashboardTotalCustomerTag 获取整体经营数据（客群+客户维度）
func (s *sAnalyticsTrade) GetSellerDashboardTotalCustomerTag(ctx context.Context, in *model.SellerDashboardInput) (
	out *model.SellerDashboardTotalCustomerTagOutput, err error) {
	out = &model.SellerDashboardTotalCustomerTagOutput{}

	//获取经营流水数据看板
	salesAmountCustomerTag, errSalesAmountCustomerTag := s.GetSellerDashboardSalesAmountCustomerTag(ctx, in)
	if errSalesAmountCustomerTag != nil {
		return out, errSalesAmountCustomerTag
	}
	if salesAmountCustomerTag != nil {
		errScan := gconv.Scan(&salesAmountCustomerTag.SalesAmountDashboard, &out.SalesAmountDashboard)
		if errScan != nil {
			return out, errScan
		}
	}

	//获取实际收入数据看板
	realAmountTag, errRealAmountTag := s.GetSellerDashboardRealAmountCustomerTag(ctx, in)
	if errRealAmountTag != nil {
		return out, errRealAmountTag
	}
	if realAmountTag != nil {
		errScan := gconv.Scan(&realAmountTag.RealAmountDashboard, &out.RealAmountDashboard)
		if errScan != nil {
			return out, errScan
		}
	}

	//获取成本数据看板
	//To do 项目

	//获取毛利数据看板
	//To do 项目

	return
}

// GetSellerSkuAmountRange 获取商品Sku销售及其它相关数据、金额
func (s *sAnalyticsTrade) GetSellerSkuAmountRange(ctx context.Context, in *model.SellerDashboardInput) (
	out *model.SellerDashboardSkuList, err error) {
	out = &model.SellerDashboardSkuList{}

	out, err = s.GetSellerSkuAmountDAO(ctx, in)
	if err != nil {
		return out, err
	}
	itemIds := gdb.ListItemValuesUnique(out, "ItemId")
	itemIdsArray := gconv.Int64s(itemIds)

	err = dao.ProductItem.Ctx(ctx).
		WhereIn(dao.ProductItem.Columns().ItemId, itemIds).
		Limit(len(itemIds)).
		ScanList(out, "ProductItem", "ItemId")

	if err != nil {
		return out, err
	}

	//计算销售比重
	totalSalesAmount := float64(0)
	for i := range *out {
		totalSalesAmount = totalSalesAmount + (*out)[i].ItemSalesAmount
	}

	itemIdsNew := make([]uint64, 0)
	for _, itemId := range itemIdsArray {
		itemIdsNew = append(itemIdsNew, uint64(itemId))
	}
	// 扫描单位
	productUnits, errProductUnit := service.ProductItemUnit().GetSkuUnitMapForBuyer(ctx, itemIdsNew)
	if errProductUnit != nil {
		return nil, errProductUnit
	}
	// 扫描规格
	specVoMap, errSpecVoMap := service.ProductSpec().GetSkuSpecMap(ctx, itemIdsNew)
	if errSpecVoMap != nil {
		return nil, errSpecVoMap
	}

	for i := range *out {
		if unit, ok := productUnits[uint64((*out)[i].ItemId)]; ok {
			(*out)[i].Unit = unit
		}
		if spec, ok := specVoMap[uint64((*out)[i].ItemId)]; ok {
			(*out)[i].Spec = spec
		}
		//销售比重，注意处理总销售额为0的情况
		if totalSalesAmount > 0 {
			(*out)[i].ItemSalesPercent = (*out)[i].ItemSalesAmount / totalSalesAmount * 100
		} else {
			(*out)[i].ItemSalesPercent = 0
		}
		//毛利率，注意处理销售额为0的情况
		if (*out)[i].ItemSalesAmount > 0 {
			(*out)[i].ItemProfitPercent = (*out)[i].ItemProfitAmount / (*out)[i].ItemSalesAmount * 100
		} else {
			(*out)[i].ItemProfitPercent = 0
		}
		//销售均价
		if (*out)[i].SalesNum <= 0 {
			(*out)[i].SalesAveragePrice = 0
		} else {
			(*out)[i].SalesAveragePrice = (*out)[i].ItemSalesAmount / (*out)[i].SalesNum
		}
	}

	return
}

// GetSellerSkuAmount 获取商品Sku销售及其它相关数据、金额
func (s *sAnalyticsTrade) GetSellerSkuAmount(ctx context.Context, in *model.SellerDashboardInput) (
	out *model.SellerDashboardSkuList, err error) {
	out = &model.SellerDashboardSkuList{}

	//获取当前周期数据
	out, err = s.GetSellerSkuAmountRange(ctx, in)
	if err != nil {
		return out, err
	}
	outMp := make(map[uint]*model.SellerDashboardSkuVo, len(*out))
	for _, item := range *out {
		outMp[item.ItemId] = item
	}

	//获取上个周期数据
	timePeriod, errTimePeriod := s.GetTimeRangeByTimeType(&model.DashBoardTimeRangeInput{TimeRange: in.TimeRange, TimeRangeType: in.TimeRangeType})
	if errTimePeriod != nil {
		return out, errTimePeriod
	}
	previous, errPrevious := s.GetSellerSkuAmountRange(ctx, &model.SellerDashboardInput{
		StoreId: in.StoreId,
		TimeRange: model.TimeRange{
			StartTime: timePeriod.PreviousStartTime,
			EndTime:   timePeriod.PreviousEndTime,
		},
		TimeRangeType: in.TimeRangeType,
	})
	if errPrevious != nil {
		return out, errPrevious
	}
	previousMp := make(map[uint]*model.SellerDashboardSkuVo, len(*out))
	for _, item := range *previous {
		previousMp[item.ItemId] = item
	}

	//计算销售额环比和毛利率环比
	for i := range *out {
		//销售额环比
		if _, ok := previousMp[(*out)[i].ItemId]; !ok {
			(*out)[i].SalesSequentialRate = 0
		} else {
			if _, ok = outMp[(*out)[i].ItemId]; !ok {
				(*out)[i].SalesSequentialRate = -100
			} else {
				if previousMp[(*out)[i].ItemId].ItemSalesAmount > 0 {
					(*out)[i].SalesSequentialRate = (outMp[(*out)[i].ItemId].ItemSalesAmount - previousMp[(*out)[i].ItemId].ItemSalesAmount) / previousMp[(*out)[i].ItemId].ItemSalesAmount * 100
				}
			}
		}

		//毛利率环比
		//毛利率可能为负的
		if _, ok := previousMp[(*out)[i].ItemId]; !ok {
			(*out)[i].ProfitSequentialRate = 0
		} else {
			if _, ok = outMp[(*out)[i].ItemId]; !ok {
				(*out)[i].SalesSequentialRate = -100
			} else {
				if previousMp[(*out)[i].ItemId].ItemProfitPercent != 0 {
					(*out)[i].ProfitSequentialRate = (outMp[(*out)[i].ItemId].ItemProfitPercent - previousMp[(*out)[i].ItemId].ItemProfitPercent) / math.Abs(previousMp[(*out)[i].ItemId].ItemProfitPercent) * 100
				}
			}
		}
	}

	return
}

// GetSellerDashboardSku 商品SKU视角
func (s *sAnalyticsTrade) GetSellerDashboardSku(ctx context.Context, in *model.SellerDashboardSkuInput) (
	out *model.SellerDashboardSkuOutput, err error) {
	out = &model.SellerDashboardSkuOutput{
		Items: make([]*model.SellerDashboardSkuVo, 0),
		Page:  in.Page, Size: in.Size,
	}

	timePeriod, errTimePeriod := s.GetTimeRangeByTimeType(&model.DashBoardTimeRangeInput{TimeRange: in.TimeRange, TimeRangeType: in.TimeRangeType})
	if errTimePeriod != nil {
		return out, errTimePeriod
	}

	list, errList := s.GetSellerSkuAmount(ctx, &model.SellerDashboardInput{
		StoreId: in.StoreId,
		TimeRange: model.TimeRange{
			StartTime: timePeriod.CurrentStartTime,
			EndTime:   timePeriod.CurrentEndTime,
		},
		TimeRangeType: in.TimeRangeType,
	})

	if errList != nil {
		return out, errList
	}

	out.Records = len(*list)
	out.Total = int(math.Ceil(float64(out.Records) / float64(out.Size)))

	if out.Records > 0 {
		if in.Size < out.Records {
			start := in.Size * (in.Page - 1)
			end := in.Size*in.Page - 1
			if in.Page == out.Total {
				end = out.Records - 1
			}
			for i := start; i <= end; i++ {
				out.Items = append(out.Items, (*list)[i])
			}
		} else {
			for i := 0; i <= out.Records-1; i++ {
				out.Items = append(out.Items, (*list)[i])
			}
		}
	}

	return
}

// SortBySpuGroup 定义一个函数来对 []*DashboardSpuGroupCol 切片按照 CurrentRangeAmount 字段进行排序
func SortBySpuGroup(slice []*model.DashboardSpuGroupCol) {
	sort.Slice(slice, func(i, j int) bool {
		return slice[i].CurrentRangeAmount > slice[j].CurrentRangeAmount
	})
}

// GetSellerDashboardSpuGroup 商品SPU视角(品类维度)
func (s *sAnalyticsTrade) GetSellerDashboardSpuGroup(ctx context.Context, in *model.SellerDashboardInput) (
	out *model.SellerDashboardSalesAmountSpuGroupOutput, err error) {
	out = &model.SellerDashboardSalesAmountSpuGroupOutput{
		SalesAmountDashboard: make([]*model.DashboardSpuGroupCol, 0),
	}

	input := &model.SellerDashboardInput{}
	errInput := gconv.Scan(in, input)
	if errInput != nil {
		return out, errInput
	}

	timePeriod, errTimePeriod := s.GetTimeRangeByTimeType(&model.DashBoardTimeRangeInput{TimeRange: in.TimeRange, TimeRangeType: in.TimeRangeType})
	if errTimePeriod != nil {
		return out, errTimePeriod
	}

	//当前周期销售流水
	input.StartTime = timePeriod.CurrentStartTime
	input.EndTime = timePeriod.CurrentEndTime
	salesAmountCurrent, errSalesAmountCurrent := s.CalculateSpuGroupSaleAmountDao(ctx, input)
	if errSalesAmountCurrent != nil {
		return out, errSalesAmountCurrent
	}

	//全周期销售流水（去年同期的起始时间，到当前周期的结束时间）
	input.StartTime = timePeriod.LastYearStartTime
	input.EndTime = timePeriod.CurrentEndTime
	salesAmountMax, errSalesAmountMax := s.CalculateSpuGroupSaleAmountDao(ctx, input)
	if errSalesAmountMax != nil {
		return out, errSalesAmountMax
	}

	//上个周期销售流水
	input.StartTime = timePeriod.PreviousStartTime
	input.EndTime = timePeriod.PreviousEndTime
	salesAmountPrevious, errSalesAmountPrevious := s.CalculateSpuGroupSaleAmountDao(ctx, input)
	if errSalesAmountPrevious != nil {
		return out, errSalesAmountPrevious
	}

	//去年同期销售流水
	input.StartTime = timePeriod.LastYearStartTime
	input.EndTime = timePeriod.LastYearEndTime
	salesAmountLastYear, errSalesAmountLastYear := s.CalculateSpuGroupSaleAmountDao(ctx, input)
	if errSalesAmountLastYear != nil {
		return out, errSalesAmountLastYear
	}

	salesAmountStoreIdCurrentMp := make(map[int64]model.DashboardSpuGroupCol, 0)
	for _, it := range *salesAmountCurrent {
		if _, ok := salesAmountStoreIdCurrentMp[it.GroupId]; !ok {
			salesAmountStoreIdCurrentMp[it.GroupId] = model.DashboardSpuGroupCol{}
		}
		salesAmountStoreIdCurrentMp[it.GroupId] = model.DashboardSpuGroupCol{
			GroupId:             it.GroupId,
			CurrentRangeAmount:  it.Amount,
			CurrentRangePercent: it.Percent,
		}
	}

	salesAmountStoreIdPreviousMp := make(map[int64]model.DashboardSpuGroupCol, 0)
	for _, it := range *salesAmountPrevious {
		if _, ok := salesAmountStoreIdPreviousMp[it.GroupId]; !ok {
			salesAmountStoreIdPreviousMp[it.GroupId] = model.DashboardSpuGroupCol{}
		}
		salesAmountStoreIdPreviousMp[it.GroupId] = model.DashboardSpuGroupCol{
			GroupId:             it.GroupId,
			CurrentRangeAmount:  it.Amount,
			CurrentRangePercent: it.Percent,
		}
	}

	salesAmountStoreIdLastYearMp := make(map[int64]model.DashboardSpuGroupCol, 0)
	for _, it := range *salesAmountLastYear {
		if _, ok := salesAmountStoreIdLastYearMp[it.GroupId]; !ok {
			salesAmountStoreIdLastYearMp[it.GroupId] = model.DashboardSpuGroupCol{}
		}
		salesAmountStoreIdLastYearMp[it.GroupId] = model.DashboardSpuGroupCol{
			GroupId:             it.GroupId,
			CurrentRangeAmount:  it.Amount,
			CurrentRangePercent: it.Percent,
		}
	}

	totalCurrent := float64(0)
	totalPrevious := float64(0)
	totalLastYear := float64(0)

	if len(*salesAmountMax) > 0 {
		for _, item := range *salesAmountMax {
			out.SalesAmountDashboard = append(out.SalesAmountDashboard, &model.DashboardSpuGroupCol{
				GroupId:                  item.GroupId,
				GroupName:                item.GroupName,
				CurrentRangeAmount:       salesAmountStoreIdCurrentMp[item.GroupId].CurrentRangeAmount,
				CurrentRangePercent:      salesAmountStoreIdCurrentMp[item.GroupId].CurrentRangePercent,
				PreviousRangeAmount:      salesAmountStoreIdPreviousMp[item.GroupId].CurrentRangeAmount,
				PreviousRangePercent:     salesAmountStoreIdPreviousMp[item.GroupId].CurrentRangePercent,
				LastYearSameRangeAmount:  salesAmountStoreIdLastYearMp[item.GroupId].CurrentRangeAmount,
				LastYearSameRangePercent: salesAmountStoreIdLastYearMp[item.GroupId].CurrentRangePercent,
			})
			totalCurrent = totalCurrent + salesAmountStoreIdCurrentMp[item.GroupId].CurrentRangeAmount
			totalPrevious = totalPrevious + salesAmountStoreIdPreviousMp[item.GroupId].CurrentRangeAmount
			totalLastYear = totalLastYear + salesAmountStoreIdLastYearMp[item.GroupId].CurrentRangeAmount
		}
	}

	//统一计算，同比和环比
	dashboards := make([]DashboardGrowth, 0, len(out.SalesAmountDashboard))
	errScan := gconv.Scan(out.SalesAmountDashboard, &dashboards)
	if errScan != nil {
		return out, errScan
	}
	dashboards = CalculateGrowthRates(dashboards)
	errScan = gconv.Scan(dashboards, &out.SalesAmountDashboard)
	if errScan != nil {
		return out, errScan
	}
	//总额计算，总同比和总环比
	out.SalesAmountSum = CalculateGrowthAndSum(dashboards)

	//计算占比
	for i := range out.SalesAmountDashboard {
		if totalCurrent != 0 {
			out.SalesAmountDashboard[i].CurrentRangePercent = out.SalesAmountDashboard[i].CurrentRangeAmount / totalCurrent * 100
		}
		if totalPrevious != 0 {
			out.SalesAmountDashboard[i].PreviousRangePercent = out.SalesAmountDashboard[i].PreviousRangeAmount / totalPrevious * 100
		}
		if totalLastYear != 0 {
			out.SalesAmountDashboard[i].LastYearSameRangePercent = out.SalesAmountDashboard[i].LastYearSameRangeAmount / totalLastYear * 100
		}
	}

	//排序
	SortBySpuGroup(out.SalesAmountDashboard)

	return
}

// GetSellerDashboardSpuGroupTagOld 商品SPU视角(客群+品类维度)---去重版本的统计方面，仅保留记录，非当前业务采用的统计口径
func (s *sAnalyticsTrade) GetSellerDashboardSpuGroupTagOld(ctx context.Context, in *model.SellerDashboardInput) (
	out *model.SellerDashboardSalesAmountSpuGroupTagOutput, err error) {
	out = &model.SellerDashboardSalesAmountSpuGroupTagOutput{}

	//门店是独立的，总销售额以门店的金额相加，就不会计重
	customer, errCustomer := s.GetSellerDashboardSalesAmountCustomer(ctx, in)
	if errCustomer != nil {
		return out, errCustomer
	}

	totalCurrent := float64(0)
	totalPrevious := float64(0)
	totalLastYear := float64(0)
	for i := range customer.SalesAmountDashboard {
		totalCurrent = totalCurrent + customer.SalesAmountDashboard[i].CurrentRangeAmount
		totalPrevious = totalPrevious + customer.SalesAmountDashboard[i].PreviousRangeAmount
		totalLastYear = totalLastYear + customer.SalesAmountDashboard[i].LastYearSameRangeAmount
	}

	//获取客群统计信息
	totalTag, errTag := s.GetSellerDashboardSalesAmountTag(ctx, in)
	if errTag != nil {
		return out, errTag
	}

	tagMp := make(map[int64]*entity.StoreTag, 0)
	tagSumMp := make(map[int64]*model.DashboardTotalTagCol, 0)
	for _, item := range totalTag.SalesAmountDashboard {
		if _, ok := tagMp[int64(item.CustomerTagId)]; !ok {
			tagMp[int64(item.CustomerTagId)] = &entity.StoreTag{}
			tagSumMp[int64(item.CustomerTagId)] = &model.DashboardTotalTagCol{}
		}
		tagMp[int64(item.CustomerTagId)] = item.CustomerTag
		tagSumMp[int64(item.CustomerTagId)] = item
	}

	tagIds := gdb.ListItemValuesUnique(totalTag.SalesAmountDashboard, "CustomerTagId")
	tagIdsArray := gconv.Int64s(tagIds)

	//获取品类统计信息
	for _, tagId := range tagIdsArray {
		group, errGroup := s.GetSellerDashboardSpuGroup(ctx, &model.SellerDashboardInput{
			StoreId:        in.StoreId,
			TimeRange:      in.TimeRange,
			TimeRangeType:  in.TimeRangeType,
			CustomerTagIds: []uint64{uint64(tagId)},
		})
		if errGroup != nil {
			return out, errGroup
		}
		out.SalesAmountDashboard = append(out.SalesAmountDashboard, &model.DashboardSpuGroupTagCol{
			CustomerTagId:            uint(tagId),
			CustomerTag:              tagMp[int64(tagId)],
			GroupRows:                group.SalesAmountDashboard,
			CurrentRangeAmount:       tagSumMp[tagId].CurrentRangeAmount,
			CurrentRangePercent:      tagSumMp[tagId].CurrentRangePercent,
			PreviousRangeAmount:      tagSumMp[tagId].PreviousRangeAmount,
			PreviousRangePercent:     tagSumMp[tagId].PreviousRangePercent,
			LastYearSameRangeAmount:  tagSumMp[tagId].LastYearSameRangeAmount,
			LastYearSameRangePercent: tagSumMp[tagId].LastYearSameRangePercent,
			YearOverYearGrowthRate:   tagSumMp[tagId].YearOverYearGrowthRate,
			SequentialGrowthRate:     tagSumMp[tagId].SequentialGrowthRate,
		})
	}

	//重新计算占比，以商品SPU占所有客户的为统计口径
	for i := range out.SalesAmountDashboard {
		for j := range out.SalesAmountDashboard[i].GroupRows {
			out.SalesAmountDashboard[i].GroupRows[j].CurrentRangePercent = 0
			out.SalesAmountDashboard[i].GroupRows[j].PreviousRangePercent = 0
			out.SalesAmountDashboard[i].GroupRows[j].LastYearSameRangePercent = 0
			if totalCurrent != 0 {
				out.SalesAmountDashboard[i].GroupRows[j].CurrentRangePercent = out.SalesAmountDashboard[i].GroupRows[j].CurrentRangeAmount / totalCurrent * 100
			}
			if totalPrevious != 0 {
				out.SalesAmountDashboard[i].GroupRows[j].PreviousRangePercent = out.SalesAmountDashboard[i].GroupRows[j].PreviousRangeAmount / totalPrevious * 100
			}
			if totalLastYear != 0 {
				out.SalesAmountDashboard[i].GroupRows[j].LastYearSameRangePercent = out.SalesAmountDashboard[i].GroupRows[j].LastYearSameRangeAmount / totalLastYear * 100
			}
		}
	}

	//总额计算，总同比和总环比
	errScan := gconv.Scan(totalTag.SalesAmountSum, &out.SalesAmountSum)
	if errScan != nil {
		return out, errScan
	}

	return
}

// GetSellerDashboardSpuGroupTag 商品SPU视角(客群+品类维度)---非去重版本的统计方面，当前业务所使用的
func (s *sAnalyticsTrade) GetSellerDashboardSpuGroupTag(ctx context.Context, in *model.SellerDashboardInput) (
	out *model.SellerDashboardSalesAmountSpuGroupTagOutput, err error) {
	out = &model.SellerDashboardSalesAmountSpuGroupTagOutput{
		SalesAmountDashboard: make([]*model.DashboardSpuGroupTagCol, 0),
	}

	//获取客群统计信息
	totalTag, errTag := s.GetSellerDashboardSalesAmountTag(ctx, in)
	if errTag != nil {
		return out, errTag
	}

	tagMp := make(map[int64]*entity.StoreTag, 0)
	for _, item := range totalTag.SalesAmountDashboard {
		if _, ok := tagMp[int64(item.CustomerTagId)]; !ok {
			tagMp[int64(item.CustomerTagId)] = &entity.StoreTag{}
		}
		tagMp[int64(item.CustomerTagId)] = item.CustomerTag
	}

	tagIds := gdb.ListItemValuesUnique(totalTag.SalesAmountDashboard, "CustomerTagId")
	tagIdsArray := gconv.Int64s(tagIds)

	//获取品类统计信息
	for _, tagId := range tagIdsArray {
		group, errGroup := s.GetSellerDashboardSpuGroup(ctx, &model.SellerDashboardInput{
			StoreId:        in.StoreId,
			TimeRange:      in.TimeRange,
			TimeRangeType:  in.TimeRangeType,
			CustomerTagIds: []uint64{uint64(tagId)},
		})
		if errGroup != nil {
			return out, errGroup
		}
		out.SalesAmountDashboard = append(out.SalesAmountDashboard, &model.DashboardSpuGroupTagCol{
			CustomerTagId:           uint(tagId),
			CustomerTag:             tagMp[int64(tagId)],
			GroupRows:               group.SalesAmountDashboard,
			CurrentRangeAmount:      group.SalesAmountSum.CurrentRangeAmount,
			PreviousRangeAmount:     group.SalesAmountSum.PreviousRangeAmount,
			LastYearSameRangeAmount: group.SalesAmountSum.LastYearSameRangeAmount,
			YearOverYearGrowthRate:  group.SalesAmountSum.YearOverYearGrowthRate,
			SequentialGrowthRate:    group.SalesAmountSum.SequentialGrowthRate,
		})
	}

	//统一计算，同比和环比
	dashboards := make([]DashboardGrowth, 0, len(out.SalesAmountDashboard))
	errScan := gconv.Scan(out.SalesAmountDashboard, &dashboards)
	if errScan != nil {
		return out, errScan
	}
	dashboards = CalculateGrowthRates(dashboards)
	errScan = gconv.Scan(dashboards, &out.SalesAmountDashboard)
	if errScan != nil {
		return out, errScan
	}
	//总额计算，总同比和总环比
	out.SalesAmountSum = CalculateGrowthAndSum(dashboards)

	//重新计算占比，以商品分类占当期所有的为统计口径
	for i := range out.SalesAmountDashboard {
		//客群
		if out.SalesAmountSum.CurrentRangeAmount != 0 {
			out.SalesAmountDashboard[i].CurrentRangePercent = out.SalesAmountDashboard[i].CurrentRangeAmount / out.SalesAmountSum.CurrentRangeAmount * 100
		}
		if out.SalesAmountSum.PreviousRangeAmount != 0 {
			out.SalesAmountDashboard[i].PreviousRangePercent = out.SalesAmountDashboard[i].PreviousRangeAmount / out.SalesAmountSum.PreviousRangeAmount * 100
		}
		if out.SalesAmountSum.LastYearSameRangeAmount != 0 {
			out.SalesAmountDashboard[i].LastYearSameRangePercent = out.SalesAmountDashboard[i].LastYearSameRangeAmount / out.SalesAmountSum.LastYearSameRangeAmount * 100
		}
		//商品分组
		for j := range out.SalesAmountDashboard[i].GroupRows {
			out.SalesAmountDashboard[i].GroupRows[j].CurrentRangePercent = 0
			out.SalesAmountDashboard[i].GroupRows[j].PreviousRangePercent = 0
			out.SalesAmountDashboard[i].GroupRows[j].LastYearSameRangePercent = 0
			if out.SalesAmountSum.CurrentRangeAmount != 0 {
				out.SalesAmountDashboard[i].GroupRows[j].CurrentRangePercent = out.SalesAmountDashboard[i].GroupRows[j].CurrentRangeAmount / out.SalesAmountSum.CurrentRangeAmount * 100
			}
			if out.SalesAmountSum.PreviousRangeAmount != 0 {
				out.SalesAmountDashboard[i].GroupRows[j].PreviousRangePercent = out.SalesAmountDashboard[i].GroupRows[j].PreviousRangeAmount / out.SalesAmountSum.PreviousRangeAmount * 100
			}
			if out.SalesAmountSum.LastYearSameRangeAmount != 0 {
				out.SalesAmountDashboard[i].GroupRows[j].LastYearSameRangePercent = out.SalesAmountDashboard[i].GroupRows[j].LastYearSameRangeAmount / out.SalesAmountSum.LastYearSameRangeAmount * 100
			}
		}
	}

	return
}

// GetSellerDashboardCostAmountCustomer 获取经营成本（客户维度）
func (s *sAnalyticsTrade) GetSellerDashboardCostAmountCustomer(ctx context.Context, in *model.SellerDashboardInput) (
	out *model.SellerDashboardCostAmountCustomerOutput, err error) {
	out = &model.SellerDashboardCostAmountCustomerOutput{}

	input := &model.SellerDashboardInput{}
	errInput := gconv.Scan(in, input)
	if errInput != nil {
		return out, errInput
	}

	timePeriod, errTimePeriod := s.GetTimeRangeByTimeType(&model.DashBoardTimeRangeInput{TimeRange: in.TimeRange, TimeRangeType: in.TimeRangeType})
	if errTimePeriod != nil {
		return out, errTimePeriod
	}

	//当前周期经营成本
	input.StartTime = timePeriod.CurrentStartTime
	input.EndTime = timePeriod.CurrentEndTime
	costAmountCurrent, errCostAmountCurrent := s.CalculateCostAmountTotalCustomerDao(ctx, input)
	if errCostAmountCurrent != nil {
		return out, errCostAmountCurrent
	}
	costAmountStoreIdCurrentMp := s.buildStoreIdCustomerMap(costAmountCurrent)

	//上个周期经营成本
	input.StartTime = timePeriod.PreviousStartTime
	input.EndTime = timePeriod.PreviousEndTime
	costAmountPrevious, errCostAmountPrevious := s.CalculateCostAmountTotalCustomerDao(ctx, input)
	if errCostAmountPrevious != nil {
		return out, errCostAmountPrevious
	}
	costAmountStoreIdPreviousMp := s.buildStoreIdCustomerMap(costAmountPrevious)

	//去年同期经营成本
	input.StartTime = timePeriod.LastYearStartTime
	input.EndTime = timePeriod.LastYearEndTime
	costAmountLastYear, errCostAmountLastYear := s.CalculateCostAmountTotalCustomerDao(ctx, input)
	if errCostAmountLastYear != nil {
		return out, errCostAmountLastYear
	}
	costAmountStoreIdLastYearMp := s.buildStoreIdCustomerMap(costAmountLastYear)

	//全周期经营成本（去年同期的起始时间，到当前周期的结束时间）
	input.StartTime = timePeriod.LastYearStartTime
	input.EndTime = timePeriod.CurrentEndTime
	costAmountMax, errCostAmountMax := s.CalculateCostAmountTotalCustomerDao(ctx, input)
	if errCostAmountMax != nil {
		return out, errCostAmountMax
	}
	if len(*costAmountMax) > 0 {
		for _, item := range *costAmountMax {
			out.CostAmountDashboard = append(out.CostAmountDashboard, &model.DashboardTotalCustomerCol{
				BuyerStoreId:             item.StoreId,
				Store:                    item.Store,
				CustomerTags:             item.CustomerTags,
				CurrentRangeAmount:       costAmountStoreIdCurrentMp[item.StoreId].CurrentRangeAmount,
				CurrentRangePercent:      costAmountStoreIdCurrentMp[item.StoreId].CurrentRangePercent,
				PreviousRangeAmount:      costAmountStoreIdPreviousMp[item.StoreId].CurrentRangeAmount,
				PreviousRangePercent:     costAmountStoreIdPreviousMp[item.StoreId].CurrentRangePercent,
				LastYearSameRangeAmount:  costAmountStoreIdLastYearMp[item.StoreId].CurrentRangeAmount,
				LastYearSameRangePercent: costAmountStoreIdLastYearMp[item.StoreId].CurrentRangePercent,
			})
		}
	}

	//统一计算，同比和环比
	dashboards := make([]DashboardGrowth, 0, len(out.CostAmountDashboard))
	errScan := gconv.Scan(out.CostAmountDashboard, &dashboards)
	if errScan != nil {
		return out, errScan
	}
	dashboards = CalculateGrowthRates(dashboards)
	errScan = gconv.Scan(dashboards, &out.CostAmountDashboard)
	if errScan != nil {
		return out, errScan
	}
	//总额计算，总同比和总环比
	out.CostAmountSum = CalculateGrowthAndSum(dashboards)

	return
}

// GetSellerCostAmountTotalTag 获取营业成本(客群维度)
func (s *sAnalyticsTrade) GetSellerCostAmountTotalTag(ctx context.Context, in *model.SellerDashboardInput) (
	out *model.SellerDashboardTagOutput, err error) {
	out = &model.SellerDashboardTagOutput{}

	customer, errOut := s.CalculateCostAmountTotalCustomerDao(ctx, in)
	if errOut != nil {
		return out, errOut
	}

	//门店是独立的，总销售额以门店的金额相加，就不会计重
	totalAmount := float64(0)

	// 按照客群聚合
	tagAmountMp := make(map[int64]*model.SellerDashboardTagVo, 0)

	for i := range *customer {
		if len((*customer)[i].CustomerTags) == 0 {
			if _, ok := tagAmountMp[0]; !ok {
				tagAmountMp[0] = &model.SellerDashboardTagVo{}
			}
			// 无标签的客群，标记为0
			tagAmountMp[0].Amount = tagAmountMp[0].Amount + (*customer)[i].Amount
			tagAmountMp[0].TagId = 0
		} else {
			for _, tag := range (*customer)[i].CustomerTags {
				if _, ok := tagAmountMp[tag.TagId]; !ok {
					tagAmountMp[tag.TagId] = &model.SellerDashboardTagVo{}
				}
				tagAmountMp[tag.TagId].Amount = tagAmountMp[tag.TagId].Amount + (*customer)[i].Amount
				tagAmountMp[tag.TagId].TagId = tag.TagId
			}
		}
		totalAmount = totalAmount + (*customer)[i].Amount
	}

	percent := float64(0)

	for _, item := range tagAmountMp {
		if totalAmount > 0 {
			percent = item.Amount / totalAmount * 100
		}
		if in.CustomerTagIds == nil {
			*out = append(*out, &model.SellerDashboardTagVo{
				TagId:   item.TagId,
				Amount:  item.Amount,
				Percent: percent,
			})
		} else {
			if array.ContainsValue(in.CustomerTagIds, uint64(item.TagId)) {
				*out = append(*out, &model.SellerDashboardTagVo{
					TagId:   item.TagId,
					Amount:  item.Amount,
					Percent: percent,
				})
			}
		}
	}

	tagIds := gdb.ListItemValuesUnique(out, "TagId")
	err = dao.StoreTag.Ctx(ctx).
		WhereIn(dao.StoreTag.Columns().TagId, tagIds).
		Limit(len(tagIds)).
		ScanList(out, "CustomerTag", "TagId")

	if err != nil {
		return out, err
	}

	// 排序
	SortByTagAmount(*out)

	return
}

// GetSellerDashboardCostAmountTag 获取经营成本（客群维度）
func (s *sAnalyticsTrade) GetSellerDashboardCostAmountTag(ctx context.Context, in *model.SellerDashboardInput) (
	out *model.SellerDashboardCostAmountTagOutput, err error) {
	out = &model.SellerDashboardCostAmountTagOutput{}

	input := &model.SellerDashboardInput{}
	errInput := gconv.Scan(in, input)
	if errInput != nil {
		return out, errInput
	}

	timePeriod, errTimePeriod := s.GetTimeRangeByTimeType(&model.DashBoardTimeRangeInput{TimeRange: in.TimeRange, TimeRangeType: in.TimeRangeType})
	if errTimePeriod != nil {
		return out, errTimePeriod
	}

	//当前周期经营成本
	input.StartTime = timePeriod.CurrentStartTime
	input.EndTime = timePeriod.CurrentEndTime
	costAmountCurrent, errCostAmountCurrent := s.GetSellerCostAmountTotalTag(ctx, input)
	if errCostAmountCurrent != nil {
		return out, errCostAmountCurrent
	}
	costAmountTagIdCurrentMp := s.buildTagIdTagMap(costAmountCurrent)

	//上个周期经营成本
	input.StartTime = timePeriod.PreviousStartTime
	input.EndTime = timePeriod.PreviousEndTime
	costAmountPrevious, errCostAmountPrevious := s.GetSellerCostAmountTotalTag(ctx, input)
	if errCostAmountPrevious != nil {
		return out, errCostAmountPrevious
	}
	costAmountTagIdPreviousMp := s.buildTagIdTagMap(costAmountPrevious)

	//去年同期经营成本
	input.StartTime = timePeriod.LastYearStartTime
	input.EndTime = timePeriod.LastYearEndTime
	costAmountLastYear, errCostAmountLastYear := s.GetSellerCostAmountTotalTag(ctx, input)
	if errCostAmountLastYear != nil {
		return out, errCostAmountLastYear
	}
	costAmountTagIdLastYearMp := s.buildTagIdTagMap(costAmountLastYear)

	//全周期经营成本（去年同期的起始时间，到当前周期的结束时间）
	input.StartTime = timePeriod.LastYearStartTime
	input.EndTime = timePeriod.CurrentEndTime
	costAmountMax, errCostAmountMax := s.GetSellerCostAmountTotalTag(ctx, input)
	if errCostAmountMax != nil {
		return out, errCostAmountMax
	}
	if len(*costAmountMax) > 0 {
		for _, item := range *costAmountMax {
			tagId := uint(item.TagId)
			out.CostAmountDashboard = append(out.CostAmountDashboard, &model.DashboardTotalTagCol{
				CustomerTagId:            tagId,
				CustomerTag:              item.CustomerTag,
				CurrentRangeAmount:       costAmountTagIdCurrentMp[tagId].CurrentRangeAmount,
				CurrentRangePercent:      costAmountTagIdCurrentMp[tagId].CurrentRangePercent,
				PreviousRangeAmount:      costAmountTagIdPreviousMp[tagId].CurrentRangeAmount,
				PreviousRangePercent:     costAmountTagIdPreviousMp[tagId].CurrentRangePercent,
				LastYearSameRangeAmount:  costAmountTagIdLastYearMp[tagId].CurrentRangeAmount,
				LastYearSameRangePercent: costAmountTagIdLastYearMp[tagId].CurrentRangePercent,
			})
		}
	}

	//统一计算，同比和环比
	dashboards := make([]DashboardGrowth, 0, len(out.CostAmountDashboard))
	errScan := gconv.Scan(out.CostAmountDashboard, &dashboards)
	if errScan != nil {
		return out, errScan
	}
	dashboards = CalculateGrowthRates(dashboards)
	errScan = gconv.Scan(dashboards, &out.CostAmountDashboard)
	if errScan != nil {
		return out, errScan
	}

	//总额计算，总同比和总环比
	out.CostAmountSum = CalculateGrowthAndSum(dashboards)

	return
}

// GetSellerDashboardProfitAmountCustomer 获取经营毛利（客户维度）
func (s *sAnalyticsTrade) GetSellerDashboardProfitAmountCustomer(ctx context.Context, in *model.SellerDashboardInput) (
	out *model.SellerDashboardProfitAmountCustomerOutput, err error) {
	out = &model.SellerDashboardProfitAmountCustomerOutput{}

	input := &model.SellerDashboardInput{}
	errInput := gconv.Scan(in, input)
	if errInput != nil {
		return out, errInput
	}

	timePeriod, errTimePeriod := s.GetTimeRangeByTimeType(&model.DashBoardTimeRangeInput{TimeRange: in.TimeRange, TimeRangeType: in.TimeRangeType})
	if errTimePeriod != nil {
		return out, errTimePeriod
	}

	//当前周期经营毛利
	input.StartTime = timePeriod.CurrentStartTime
	input.EndTime = timePeriod.CurrentEndTime
	profitAmountCurrent, errProfitAmountCurrent := s.CalculateProfitAmountTotalCustomerDao(ctx, input)
	if errProfitAmountCurrent != nil {
		return out, errProfitAmountCurrent
	}
	profitAmountStoreIdCurrentMp := s.buildStoreIdCustomerMap(profitAmountCurrent)

	//上个周期经营毛利
	input.StartTime = timePeriod.PreviousStartTime
	input.EndTime = timePeriod.PreviousEndTime
	profitAmountPrevious, errProfitAmountPrevious := s.CalculateProfitAmountTotalCustomerDao(ctx, input)
	if errProfitAmountPrevious != nil {
		return out, errProfitAmountPrevious
	}
	profitAmountStoreIdPreviousMp := s.buildStoreIdCustomerMap(profitAmountPrevious)

	//去年同期经营毛利
	input.StartTime = timePeriod.LastYearStartTime
	input.EndTime = timePeriod.LastYearEndTime
	profitAmountLastYear, errProfitAmountLastYear := s.CalculateProfitAmountTotalCustomerDao(ctx, input)
	if errProfitAmountLastYear != nil {
		return out, errProfitAmountLastYear
	}
	profitAmountStoreIdLastYearMp := s.buildStoreIdCustomerMap(profitAmountLastYear)

	//全周期经营毛利（去年同期的起始时间，到当前周期的结束时间）
	input.StartTime = timePeriod.LastYearStartTime
	input.EndTime = timePeriod.CurrentEndTime
	profitAmountMax, errProfitAmountMax := s.CalculateProfitAmountTotalCustomerDao(ctx, input)
	if errProfitAmountMax != nil {
		return out, errProfitAmountMax
	}
	if len(*profitAmountMax) > 0 {
		for _, item := range *profitAmountMax {
			out.ProfitAmountDashboard = append(out.ProfitAmountDashboard, &model.DashboardTotalCustomerCol{
				BuyerStoreId:             item.StoreId,
				Store:                    item.Store,
				CustomerTags:             item.CustomerTags,
				CurrentRangeAmount:       profitAmountStoreIdCurrentMp[item.StoreId].CurrentRangeAmount,
				CurrentRangePercent:      profitAmountStoreIdCurrentMp[item.StoreId].CurrentRangePercent,
				PreviousRangeAmount:      profitAmountStoreIdPreviousMp[item.StoreId].CurrentRangeAmount,
				PreviousRangePercent:     profitAmountStoreIdPreviousMp[item.StoreId].CurrentRangePercent,
				LastYearSameRangeAmount:  profitAmountStoreIdLastYearMp[item.StoreId].CurrentRangeAmount,
				LastYearSameRangePercent: profitAmountStoreIdLastYearMp[item.StoreId].CurrentRangePercent,
			})
		}
	}

	//统一计算，同比和环比
	dashboards := make([]DashboardGrowth, 0, len(out.ProfitAmountDashboard))
	errScan := gconv.Scan(out.ProfitAmountDashboard, &dashboards)
	if errScan != nil {
		return out, errScan
	}
	dashboards = CalculateGrowthRates(dashboards)
	errScan = gconv.Scan(dashboards, &out.ProfitAmountDashboard)
	if errScan != nil {
		return out, errScan
	}
	//总额计算，总同比和总环比
	out.ProfitAmountSum = CalculateGrowthAndSum(dashboards)

	return
}

// GetSellerProfitAmountTotalTag 获取营业毛利(客群维度)
func (s *sAnalyticsTrade) GetSellerProfitAmountTotalTag(ctx context.Context, in *model.SellerDashboardInput) (
	out *model.SellerDashboardTagOutput, err error) {
	out = &model.SellerDashboardTagOutput{}

	customer, errOut := s.CalculateProfitAmountTotalCustomerDao(ctx, in)
	if errOut != nil {
		return out, errOut
	}

	//门店是独立的，总销售额以门店的金额相加，就不会计重
	totalAmount := float64(0)

	// 按照客群聚合
	tagAmountMp := make(map[int64]*model.SellerDashboardTagVo, 0)

	for i := range *customer {
		if len((*customer)[i].CustomerTags) == 0 {
			if _, ok := tagAmountMp[0]; !ok {
				tagAmountMp[0] = &model.SellerDashboardTagVo{}
			}
			// 无标签的客群，标记为0
			tagAmountMp[0].Amount = tagAmountMp[0].Amount + (*customer)[i].Amount
			tagAmountMp[0].TagId = 0
		} else {
			for _, tag := range (*customer)[i].CustomerTags {
				if _, ok := tagAmountMp[tag.TagId]; !ok {
					tagAmountMp[tag.TagId] = &model.SellerDashboardTagVo{}
				}
				tagAmountMp[tag.TagId].Amount = tagAmountMp[tag.TagId].Amount + (*customer)[i].Amount
				tagAmountMp[tag.TagId].TagId = tag.TagId
			}
		}
		totalAmount = totalAmount + (*customer)[i].Amount
	}

	percent := float64(0)

	for _, item := range tagAmountMp {
		if totalAmount > 0 {
			percent = item.Amount / totalAmount * 100
		}
		if in.CustomerTagIds == nil {
			*out = append(*out, &model.SellerDashboardTagVo{
				TagId:   item.TagId,
				Amount:  item.Amount,
				Percent: percent,
			})
		} else {
			if array.ContainsValue(in.CustomerTagIds, uint64(item.TagId)) {
				*out = append(*out, &model.SellerDashboardTagVo{
					TagId:   item.TagId,
					Amount:  item.Amount,
					Percent: percent,
				})
			}
		}
	}

	tagIds := gdb.ListItemValuesUnique(out, "TagId")
	err = dao.StoreTag.Ctx(ctx).
		WhereIn(dao.StoreTag.Columns().TagId, tagIds).
		Limit(len(tagIds)).
		ScanList(out, "CustomerTag", "TagId")

	if err != nil {
		return out, err
	}

	// 排序
	SortByTagAmount(*out)

	return
}

// GetSellerDashboardProfitAmountTag 获取经营毛利（客群维度）
func (s *sAnalyticsTrade) GetSellerDashboardProfitAmountTag(ctx context.Context, in *model.SellerDashboardInput) (
	out *model.SellerDashboardProfitAmountTagOutput, err error) {
	out = &model.SellerDashboardProfitAmountTagOutput{}

	input := &model.SellerDashboardInput{}
	errInput := gconv.Scan(in, input)
	if errInput != nil {
		return out, errInput
	}

	timePeriod, errTimePeriod := s.GetTimeRangeByTimeType(&model.DashBoardTimeRangeInput{TimeRange: in.TimeRange, TimeRangeType: in.TimeRangeType})
	if errTimePeriod != nil {
		return out, errTimePeriod
	}

	//当前周期经营毛利
	input.StartTime = timePeriod.CurrentStartTime
	input.EndTime = timePeriod.CurrentEndTime
	profitAmountCurrent, errProfitAmountCurrent := s.GetSellerProfitAmountTotalTag(ctx, input)
	if errProfitAmountCurrent != nil {
		return out, errProfitAmountCurrent
	}
	profitAmountTagIdCurrentMp := s.buildTagIdTagMap(profitAmountCurrent)

	//上个周期经营毛利
	input.StartTime = timePeriod.PreviousStartTime
	input.EndTime = timePeriod.PreviousEndTime
	profitAmountPrevious, errProfitAmountPrevious := s.GetSellerProfitAmountTotalTag(ctx, input)
	if errProfitAmountPrevious != nil {
		return out, errProfitAmountPrevious
	}
	profitAmountTagIdPreviousMp := s.buildTagIdTagMap(profitAmountPrevious)

	//去年同期经营毛利
	input.StartTime = timePeriod.LastYearStartTime
	input.EndTime = timePeriod.LastYearEndTime
	profitAmountLastYear, errProfitAmountLastYear := s.GetSellerProfitAmountTotalTag(ctx, input)
	if errProfitAmountLastYear != nil {
		return out, errProfitAmountLastYear
	}
	profitAmountTagIdLastYearMp := s.buildTagIdTagMap(profitAmountLastYear)

	//全周期经营毛利（去年同期的起始时间，到当前周期的结束时间）
	input.StartTime = timePeriod.LastYearStartTime
	input.EndTime = timePeriod.CurrentEndTime
	profitAmountMax, errProfitAmountMax := s.GetSellerProfitAmountTotalTag(ctx, input)
	if errProfitAmountMax != nil {
		return out, errProfitAmountMax
	}
	if len(*profitAmountMax) > 0 {
		for _, item := range *profitAmountMax {
			tagId := uint(item.TagId)
			out.ProfitAmountDashboard = append(out.ProfitAmountDashboard, &model.DashboardTotalTagCol{
				CustomerTagId:            tagId,
				CustomerTag:              item.CustomerTag,
				CurrentRangeAmount:       profitAmountTagIdCurrentMp[tagId].CurrentRangeAmount,
				CurrentRangePercent:      profitAmountTagIdCurrentMp[tagId].CurrentRangePercent,
				PreviousRangeAmount:      profitAmountTagIdPreviousMp[tagId].CurrentRangeAmount,
				PreviousRangePercent:     profitAmountTagIdPreviousMp[tagId].CurrentRangePercent,
				LastYearSameRangeAmount:  profitAmountTagIdLastYearMp[tagId].CurrentRangeAmount,
				LastYearSameRangePercent: profitAmountTagIdLastYearMp[tagId].CurrentRangePercent,
			})
		}
	}

	//统一计算，同比和环比
	dashboards := make([]DashboardGrowth, 0, len(out.ProfitAmountDashboard))
	errScan := gconv.Scan(out.ProfitAmountDashboard, &dashboards)
	if errScan != nil {
		return out, errScan
	}
	dashboards = CalculateGrowthRates(dashboards)
	errScan = gconv.Scan(dashboards, &out.ProfitAmountDashboard)
	if errScan != nil {
		return out, errScan
	}
	//总额计算，总同比和总环比
	out.ProfitAmountSum = CalculateGrowthAndSum(dashboards)

	return
}

// InitExportExtended 初始化报表，用于标准扩展字段和标准属性
func (s *sAnalyticsTrade) InitExportExtended(in *[]fyexcel.MetaCol) *fyexcel.TableMeta {
	input := make([]fyexcel.MetaCol, len(*in))
	errScan := gconv.Scan(in, &input)
	if errScan != nil {
		return &fyexcel.TableMeta{
			Meta:         input,
			HeaderNum:    1,
			IsNoShowDesc: true,
			IsNoShowEg:   true,
			IsExport:     true,
		}
	}
	//标准字段（大部分需要用到，少部分不需要）
	input = append(input, fyexcel.MetaCol{Header: "本期金额", ColWidth: 25})
	input = append(input, fyexcel.MetaCol{Header: "本期占比", ColWidth: 25})
	input = append(input, fyexcel.MetaCol{Header: "上期金额", ColWidth: 25})
	input = append(input, fyexcel.MetaCol{Header: "上期占比", ColWidth: 30})
	input = append(input, fyexcel.MetaCol{Header: "去年同期金额", ColWidth: 20})
	input = append(input, fyexcel.MetaCol{Header: "去年同期占比", ColWidth: 20})
	input = append(input, fyexcel.MetaCol{Header: "环比增长率", ColWidth: 20})
	input = append(input, fyexcel.MetaCol{Header: "同比增长率", ColWidth: 20})
	//标准属性
	return &fyexcel.TableMeta{
		Meta:         input,
		HeaderNum:    1,
		IsNoShowDesc: true,
		IsNoShowEg:   true,
		IsExport:     true,
	}
}

// AddExportFormatRows 添加表格标准格式化扩展字段（大部分场景需要用到，少部分不需要）
func (s *sAnalyticsTrade) AddExportFormatRows(in any) []interface{} {
	input := model.DashboardTotalSum{}
	errScan := gconv.Scan(in, &input)
	if errScan != nil {
		return []interface{}{0, 0, 0, 0, 0, 0, 0, 0}
	}
	return []interface{}{
		input.CurrentRangeAmount,
		fmt.Sprintf("%.2f%%", math.Round(input.CurrentRangePercent*100)/100),
		input.PreviousRangeAmount,
		fmt.Sprintf("%.2f%%", math.Round(input.PreviousRangePercent*100)/100),
		input.LastYearSameRangeAmount,
		fmt.Sprintf("%.2f%%", math.Round(input.LastYearSameRangePercent*100)/100),
		fmt.Sprintf("%.2f%%", math.Round(input.SequentialGrowthRate*100)/100),
		fmt.Sprintf("%.2f%%", math.Round(input.YearOverYearGrowthRate*100)/100),
	}
}

// ConcatSlices 定义一个泛型函数来连接两个切片
func ConcatSlices[T any](slice1, slice2 []T) []T {
	return append(slice1, slice2...)
}

// ExportSalesAmountCustomer 导出经营流水数据（客户维度）
func (s *sAnalyticsTrade) ExportSalesAmountCustomer(ctx context.Context, in *model.SellerDashboardInput) error {
	sheetName := "Sheet1"
	table := s.InitExportExtended(&[]fyexcel.MetaCol{{Header: "客户名", ColWidth: 25}, {Header: "客群标签", ColWidth: 25}})
	export := fyexcel.NewTableExport(*table)
	//in.Page = 1
	//in.Size = 10000
	list, errList := service.AnalyticsTrade().GetSellerDashboardSalesAmountCustomer(ctx, in)
	if errList != nil {
		return errList
	}
	if len(list.SalesAmountDashboard) > 0 {
		rows := make([][]interface{}, 0, len(list.SalesAmountDashboard))
		for _, v := range list.SalesAmountDashboard {
			tags := make([]string, 0)
			if len(v.CustomerTags) > 0 {
				for i := range v.CustomerTags {
					tags = append(tags, v.CustomerTags[i].TagName)
				}
			}
			rows = append(rows, ConcatSlices([]interface{}{v.Store.StoreName, gstr.Join(tags, "，")}, s.AddExportFormatRows(v)))
		}
		//合计行
		rows = append(rows, ConcatSlices([]interface{}{"合计", ""}, s.AddExportFormatRows(list.SalesAmountSum)))
		export.SetData(rows)
	}
	if err := export.DownloadData(ctx, sheetName, "sales_customer_list.xlsx"); err != nil {
		return err
	}

	return nil
}

// ExportSalesAmountTag 导出经营流水数据（客群维度）
func (s *sAnalyticsTrade) ExportSalesAmountTag(ctx context.Context, in *model.SellerDashboardInput) error {
	sheetName := "Sheet1"
	table := s.InitExportExtended(&[]fyexcel.MetaCol{{Header: "客群", ColWidth: 25}})
	export := fyexcel.NewTableExport(*table)
	list, errList := service.AnalyticsTrade().GetSellerDashboardSalesAmountTag(ctx, in)
	if errList != nil {
		return errList
	}
	if len(list.SalesAmountDashboard) > 0 {
		rows := make([][]interface{}, 0, len(list.SalesAmountDashboard))
		for _, v := range list.SalesAmountDashboard {
			tagName := "其它"
			if v.CustomerTagId != 0 {
				tagName = v.CustomerTag.TagName
			}
			rows = append(rows, ConcatSlices([]interface{}{tagName}, s.AddExportFormatRows(v)))
		}
		//合计行
		rows = append(rows, ConcatSlices([]interface{}{"合计"}, s.AddExportFormatRows(list.SalesAmountSum)))
		export.SetData(rows)
	}
	if err := export.DownloadData(ctx, sheetName, "sales_tag_list.xlsx"); err != nil {
		return err
	}

	return nil
}

// ExportRealAmountCustomer 导出经营实收数据（客户维度）
func (s *sAnalyticsTrade) ExportRealAmountCustomer(ctx context.Context, in *model.SellerDashboardInput) error {
	sheetName := "Sheet1"
	table := s.InitExportExtended(&[]fyexcel.MetaCol{{Header: "客户名", ColWidth: 25}, {Header: "客群标签", ColWidth: 25}})
	export := fyexcel.NewTableExport(*table)
	list, errList := service.AnalyticsTrade().GetSellerDashboardRealAmountCustomer(ctx, in)
	if errList != nil {
		return errList
	}

	if len(list.RealAmountDashboard) > 0 {
		rows := make([][]interface{}, 0, len(list.RealAmountDashboard))
		for _, v := range list.RealAmountDashboard {
			tags := make([]string, 0)
			if len(v.CustomerTags) > 0 {
				for i := range v.CustomerTags {
					tags = append(tags, v.CustomerTags[i].TagName)
				}
			}
			rows = append(rows, ConcatSlices([]interface{}{v.Store.StoreName, gstr.Join(tags, "，")}, s.AddExportFormatRows(v)))
		}
		//合计行
		rows = append(rows, ConcatSlices([]interface{}{"合计", ""}, s.AddExportFormatRows(list.RealAmountSum)))
		export.SetData(rows)
	}
	if err := export.DownloadData(ctx, sheetName, "real_customer_list.xlsx"); err != nil {
		return err
	}

	return nil
}

// ExportRealAmountTag 导出经营实收数据（客群维度）
func (s *sAnalyticsTrade) ExportRealAmountTag(ctx context.Context, in *model.SellerDashboardInput) error {
	sheetName := "Sheet1"
	table := s.InitExportExtended(&[]fyexcel.MetaCol{{Header: "客群", ColWidth: 25}})
	export := fyexcel.NewTableExport(*table)
	list, errList := service.AnalyticsTrade().GetSellerDashboardRealAmountTag(ctx, in)
	if errList != nil {
		return errList
	}
	if len(list.RealAmountDashboard) > 0 {
		rows := make([][]interface{}, 0, len(list.RealAmountDashboard))
		for _, v := range list.RealAmountDashboard {
			tagName := "其它"
			if v.CustomerTagId != 0 {
				tagName = v.CustomerTag.TagName
			}
			rows = append(rows, ConcatSlices([]interface{}{tagName}, s.AddExportFormatRows(v)))
		}
		//合计行
		rows = append(rows, ConcatSlices([]interface{}{"合计"}, s.AddExportFormatRows(list.RealAmountSum)))
		export.SetData(rows)
	}
	if err := export.DownloadData(ctx, sheetName, "real_tag_list.xlsx"); err != nil {
		return err
	}

	return nil
}

// ExportSku 导出经营数据（SKU商品维度）
func (s *sAnalyticsTrade) ExportSku(ctx context.Context, in *model.SellerDashboardSkuInput) error {
	sheetName := "Sheet1"
	customerListTable := fyexcel.TableMeta{
		Meta: []fyexcel.MetaCol{
			{Header: "商品编码", ColWidth: 25},
			{Header: "商品名", ColWidth: 25},
			{Header: "规格", ColWidth: 25},
			{Header: "单位", ColWidth: 25},
			{Header: "数量", ColWidth: 25},
			{Header: "销售比重(%)", ColWidth: 25},
			{Header: "毛利率(%)", ColWidth: 30},
			{Header: "销售额合计", ColWidth: 20},
			{Header: "毛利额", ColWidth: 20},
			{Header: "销售额环比", ColWidth: 20},
			{Header: "毛利率环比", ColWidth: 20},
			{Header: "销售均价", ColWidth: 20},
		},
		HeaderNum:    1,
		IsNoShowDesc: true,
		IsNoShowEg:   true,
		IsExport:     true,
	}
	export := fyexcel.NewTableExport(customerListTable)
	in.Page = 1
	in.Size = 10000
	list, errList := service.AnalyticsTrade().GetSellerDashboardSku(ctx, in)
	if errList != nil {
		return errList
	}

	if len(list.Items) > 0 {
		rows := make([][]interface{}, 0, len(list.Items))
		for _, v := range list.Items {
			spec := ""
			unit := ""
			if len(v.Spec) > 0 {
				for i := range v.Spec {
					spec = spec + v.Spec[i].Name + ":" + v.Spec[i].Item.Name + ", "
				}
			}
			if len(v.Unit) > 0 {
				for i := range v.Unit {
					if v.Unit[i].IsBase {
						unit = v.Unit[i].UnitName
					}
				}
			}
			rows = append(rows, []interface{}{
				v.ProductItem.ItemNumber,
				v.ProductItem.ItemName,
				spec,
				unit,
				v.SalesNum,
				fmt.Sprintf("%.2f%%", math.Round(v.ItemSalesPercent*100)/100),
				fmt.Sprintf("%.2f%%", math.Round(v.ItemProfitPercent*100)/100),
				v.ItemSalesAmount,
				v.ItemProfitAmount,
				fmt.Sprintf("%.2f%%", math.Round(v.SalesSequentialRate*100)/100),
				fmt.Sprintf("%.2f%%", math.Round(v.ProfitSequentialRate*100)/100),
				v.SalesAveragePrice,
			})
		}
		export.SetData(rows)
	}
	if err := export.DownloadData(ctx, sheetName, "sku_list.xlsx"); err != nil {
		return err
	}

	return nil
}

// ExportSalesAmountCustomerTag 导出经营流水数据（客群+客户维度）
func (s *sAnalyticsTrade) ExportSalesAmountCustomerTag(ctx context.Context, in *model.SellerDashboardInput) error {
	sheetName := "Sheet1"
	table := s.InitExportExtended(&[]fyexcel.MetaCol{{Header: "客群", ColWidth: 25}, {Header: "客户名", ColWidth: 25}})
	export := fyexcel.NewTableExport(*table)

	list, errList := service.AnalyticsTrade().GetSellerDashboardSalesAmountCustomerTag(ctx, in)
	if errList != nil {
		return errList
	}
	if len(list.SalesAmountDashboard) > 0 {
		rows := make([][]interface{}, 0, len(list.SalesAmountDashboard))
		for _, v := range list.SalesAmountDashboard {
			tagName := "其它"
			if v.CustomerTagId != 0 {
				tagName = v.CustomerTag.TagName
			}
			//小计行
			rows = append(rows, ConcatSlices([]interface{}{tagName, "小计"}, s.AddExportFormatRows(v)))
			for _, customer := range v.CustomerRows {
				rows = append(rows, ConcatSlices([]interface{}{tagName, customer.Store.StoreName}, s.AddExportFormatRows(customer)))
			}
		}
		//合计行
		rows = append(rows, ConcatSlices([]interface{}{"合计", ""}, s.AddExportFormatRows(list.SalesAmountSum)))
		export.SetData(rows)
	}
	if err := export.DownloadData(ctx, sheetName, "sales_customer_tag_list.xlsx"); err != nil {
		return err
	}

	return nil
}

// ExportRealAmountCustomerTag 导出经营实收数据（客群+客户维度）
func (s *sAnalyticsTrade) ExportRealAmountCustomerTag(ctx context.Context, in *model.SellerDashboardInput) error {
	sheetName := "Sheet1"
	table := s.InitExportExtended(&[]fyexcel.MetaCol{{Header: "客群", ColWidth: 25}, {Header: "客户名", ColWidth: 25}})
	export := fyexcel.NewTableExport(*table)

	list, errList := service.AnalyticsTrade().GetSellerDashboardRealAmountCustomerTag(ctx, in)
	if errList != nil {
		return errList
	}
	if len(list.RealAmountDashboard) > 0 {
		rows := make([][]interface{}, 0, len(list.RealAmountDashboard))
		for _, v := range list.RealAmountDashboard {
			tagName := "其它"
			if v.CustomerTagId != 0 {
				tagName = v.CustomerTag.TagName
			}
			//小计行
			rows = append(rows, ConcatSlices([]interface{}{tagName, "小计"}, s.AddExportFormatRows(v)))
			for _, customer := range v.CustomerRows {
				rows = append(rows, ConcatSlices([]interface{}{tagName, customer.Store.StoreName}, s.AddExportFormatRows(customer)))
			}
		}
		//合计行
		rows = append(rows, ConcatSlices([]interface{}{"合计", ""}, s.AddExportFormatRows(list.RealAmountSum)))
		export.SetData(rows)
	}
	if err := export.DownloadData(ctx, sheetName, "real_customer_tag_list.xlsx"); err != nil {
		return err
	}

	return nil
}

// ExportTotalTag 导出整体经营数据（客群维度）
func (s *sAnalyticsTrade) ExportTotalTag(ctx context.Context, in *model.SellerDashboardInput) error {
	sheetName := "Sheet1"
	table := s.InitExportExtended(&[]fyexcel.MetaCol{{Header: "项目", ColWidth: 25}})
	export := fyexcel.NewTableExport(*table)

	list, errList := service.AnalyticsTrade().GetSellerDashboardTotalTag(ctx, in)
	if errList != nil {
		return errList
	}
	rowSize := len(list.SalesAmountDashboard) + len(list.CostAmountDashboard) + len(list.ProfitAmountDashboard) + len(list.RealAmountDashboard) + 4
	rows := make([][]interface{}, 0, rowSize)
	rows = append(rows, ConcatSlices([]interface{}{"营业流水"}, s.AddExportFormatRows(list.SalesAmountSum)))
	if len(list.SalesAmountDashboard) > 0 {
		for _, v := range list.SalesAmountDashboard {
			tagName := "其它"
			if v.CustomerTagId != 0 {
				tagName = v.CustomerTag.TagName
			}
			rows = append(rows, ConcatSlices([]interface{}{tagName}, s.AddExportFormatRows(v)))
		}
	}
	rows = append(rows, ConcatSlices([]interface{}{"营业成本"}, s.AddExportFormatRows(list.CostAmountSum)))
	if len(list.CostAmountDashboard) > 0 {
		for _, v := range list.CostAmountDashboard {
			tagName := "其它"
			if v.CustomerTagId != 0 {
				tagName = v.CustomerTag.TagName
			}
			rows = append(rows, ConcatSlices([]interface{}{tagName}, s.AddExportFormatRows(v)))
		}
	}
	rows = append(rows, ConcatSlices([]interface{}{"营业毛利"}, s.AddExportFormatRows(list.ProfitAmountSum)))
	if len(list.ProfitAmountDashboard) > 0 {
		for _, v := range list.ProfitAmountDashboard {
			tagName := "其它"
			if v.CustomerTagId != 0 {
				tagName = v.CustomerTag.TagName
			}
			rows = append(rows, ConcatSlices([]interface{}{tagName}, s.AddExportFormatRows(v)))
		}
	}
	rows = append(rows, ConcatSlices([]interface{}{"营业实收"}, s.AddExportFormatRows(list.RealAmountSum)))
	if len(list.RealAmountDashboard) > 0 {
		for _, v := range list.RealAmountDashboard {
			tagName := "其它"
			if v.CustomerTagId != 0 {
				tagName = v.CustomerTag.TagName
			}
			rows = append(rows, ConcatSlices([]interface{}{tagName}, s.AddExportFormatRows(v)))
		}
	}
	export.SetData(rows)
	if err := export.DownloadData(ctx, sheetName, "total_tag_list.xlsx"); err != nil {
		return err
	}

	return nil
}

// ExportSpuGroup 导出商品SPU视角(纯按品类维度)
func (s *sAnalyticsTrade) ExportSpuGroup(ctx context.Context, in *model.SellerDashboardInput) error {
	sheetName := "Sheet1"
	table := s.InitExportExtended(&[]fyexcel.MetaCol{{Header: "产品类型", ColWidth: 25}})
	export := fyexcel.NewTableExport(*table)

	list, errList := service.AnalyticsTrade().GetSellerDashboardSpuGroup(ctx, in)
	if errList != nil {
		return errList
	}
	if len(list.SalesAmountDashboard) > 0 {
		rows := make([][]interface{}, 0, len(list.SalesAmountDashboard))
		for _, v := range list.SalesAmountDashboard {
			rows = append(rows, ConcatSlices([]interface{}{v.GroupName}, s.AddExportFormatRows(v)))
		}
		//合计行
		rows = append(rows, ConcatSlices([]interface{}{"合计"}, s.AddExportFormatRows(list.SalesAmountSum)))
		export.SetData(rows)
	}
	if err := export.DownloadData(ctx, sheetName, "product_group_list.xlsx"); err != nil {
		return err
	}

	return nil
}

// ExportSpuGroupTag 导出商品SPU视角(按客群+品类维度)
func (s *sAnalyticsTrade) ExportSpuGroupTag(ctx context.Context, in *model.SellerDashboardInput) error {
	sheetName := "Sheet1"
	table := s.InitExportExtended(&[]fyexcel.MetaCol{{Header: "客群类型", ColWidth: 25}, {Header: "产品类型", ColWidth: 25}})
	export := fyexcel.NewTableExport(*table)

	list, errList := service.AnalyticsTrade().GetSellerDashboardSpuGroupTag(ctx, in)
	if errList != nil {
		return errList
	}
	if len(list.SalesAmountDashboard) > 0 {
		rows := make([][]interface{}, 0, len(list.SalesAmountDashboard))
		for _, v := range list.SalesAmountDashboard {
			tagName := "其它"
			if v.CustomerTagId != 0 {
				tagName = v.CustomerTag.TagName
			}
			//小计行
			rows = append(rows, ConcatSlices([]interface{}{tagName, "小计"}, s.AddExportFormatRows(v)))
			for _, group := range v.GroupRows {
				rows = append(rows, ConcatSlices([]interface{}{tagName, group.GroupName}, s.AddExportFormatRows(group)))
			}
		}
		//合计行
		rows = append(rows, ConcatSlices([]interface{}{"合计", ""}, s.AddExportFormatRows(list.SalesAmountSum)))
		export.SetData(rows)
	}
	if err := export.DownloadData(ctx, sheetName, "product_group_tag_list.xlsx"); err != nil {
		return err
	}

	return nil
}
