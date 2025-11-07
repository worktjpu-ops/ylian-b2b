package analytics

import (
	"context"
	"fmt"

	"github.com/gogf/gf/v2/util/gconv"
	"yinglianai.com/internal/dao"
	"yinglianai.com/internal/model"
	"yinglianai.com/internal/service"
	"yinglianai.com/utility/mtime"
)

type sAnalyticsUser struct{}

func init() {
	service.RegisterAnalyticsUser(NewAnalyticsUser())
}

func NewAnalyticsUser() *sAnalyticsUser {
	return &sAnalyticsUser{}
}

// 获取注册用户数量
func (s *sAnalyticsUser) GetRegUser(ctx context.Context) *model.DashboardTopVo {
	topRes := &model.DashboardTopVo{}
	stime, etime := mtime.Today()

	// 获取当日新增用户量
	todayRegUser, err := dao.AnalyticsUser.GetRegUser(ctx, stime, etime)
	topRes.Today = todayRegUser

	// 昨日
	stime, etime = mtime.Yesterday()

	// 获取当日新增用户量
	yestodayRegUser, err := dao.AnalyticsUser.GetRegUser(ctx, stime, etime)
	if err == nil {
		topRes.Yestoday = yestodayRegUser

		// 计算日环比 日环比 = (当日数据 - 前一日数据) / 前一日数据 * 100%
		topRes.Daym2m = 0.0
		if gconv.Float64(yestodayRegUser) != 0 {
			topRes.Daym2m = fmt.Sprintf("%.2f", (gconv.Float64(todayRegUser)-gconv.Float64(yestodayRegUser))/gconv.Float64(yestodayRegUser)*100)
		}
	}

	// 本月
	stime, etime = mtime.Month()
	monthRegUser, err := dao.AnalyticsUser.GetRegUser(ctx, stime, etime)
	if err != nil {
		topRes.Month = monthRegUser
	}

	return topRes
}

// 获取用户时间线
func (s *sAnalyticsUser) GetUserTimeLine(ctx context.Context, input *model.TimelineInput) (out []*model.TimelineOutput, err error) {
	userTimeLine, err := dao.AnalyticsUser.GetUserTimeLine(ctx, input.Stime, input.Etime)

	if err != nil {
		return nil, err
	}

	gconv.Struct(userTimeLine, &out)

	return
}

// 获取用户数量
func (s *sAnalyticsUser) GetUserNum(ctx context.Context, input *model.TimelineInput) (out *model.AnalyticsNumOutput, err error) {
	topRes := &model.AnalyticsNumOutput{}

	// 获取当前周期内数据
	currentRegNum, err := dao.AnalyticsUser.GetRegUser(ctx, input.Stime, input.Etime)
	topRes.Current = currentRegNum

	// 上个周期
	preInput := &model.TimelineInput{}
	gconv.Struct(input, preInput)

	if input.Stime > 0 && input.Etime > 0 {
		preInput.Stime = input.Stime - (input.Etime - input.Stime)
		preInput.Etime = input.Stime

		preRegNum, err := dao.AnalyticsUser.GetRegUser(ctx, preInput.Stime, preInput.Etime)

		if err == nil {
			topRes.Pre = preRegNum

			// 计算日环比 日环比 = (当日数据 - 前一日数据) / 前一日数据 * 100%
			topRes.Daym2m = 0.0
			if gconv.Float64(preRegNum) != 0 {
				topRes.Daym2m = fmt.Sprintf("%.2f", (gconv.Float64(currentRegNum)-gconv.Float64(preRegNum))/gconv.Float64(preRegNum)*100)
			}
		}
	}

	return topRes, err
}

// GetTotalTradeUser 获取有交易的采购商总数
func (s *sAnalyticsUser) GetTotalTradeUser(ctx context.Context, in *model.AnalyticsTotalTradeUserInput) (out model.AnalyticsTotalTradeUserOutput, err error) {
	out.Count, err = dao.OrderBase.Ctx(ctx).
		Fields(dao.OrderBase.Columns().BuyerStoreId).
		WhereGTE(dao.OrderBase.Columns().CreatedAt, in.StartTime).
		WhereLT(dao.OrderBase.Columns().CreatedAt, in.EndTime).
		Group(dao.OrderBase.Columns().BuyerStoreId).
		Count()
	return
}

func (s *sAnalyticsUser) GetTotalTradeSeller(ctx context.Context, in *model.AnalyticsTotalTradeUserInput) (out model.AnalyticsTotalTradeUserOutput, err error) {
	out.Count, err = dao.OrderBase.Ctx(ctx).
		Fields(dao.OrderBase.Columns().StoreId).
		WhereGTE(dao.OrderBase.Columns().CreatedAt, in.StartTime).
		WhereLT(dao.OrderBase.Columns().CreatedAt, in.EndTime).
		Group(dao.OrderBase.Columns().StoreId).
		Count()
	return
}

func (s *sAnalyticsUser) GetOrderTopUser(ctx context.Context, in *model.AnalyticsOrderTopUserInput) (out model.AnalyticsOrderTopUserOutput, err error) {
	err = dao.OrderBase.Ctx(ctx).
		Fields("trade_order_base.store_id", "SUM(trade_order_base.order_payment_amount) AS total_order_amount", "shop_store_base.store_name").
		InnerJoin("shop_store_base", "trade_order_base.store_id = shop_store_base.store_id").
		WhereGTE(dao.OrderBase.Columns().CreatedAt, in.StartTime).
		WhereLT(dao.OrderBase.Columns().CreatedAt, in.EndTime).
		Group("trade_order_base.store_id", "shop_store_base.store_name").
		OrderDesc("total_order_amount").Limit(in.Size).Scan(&out)
	return
}

func (s *sAnalyticsUser) GetOrderTopBuyer(ctx context.Context, in *model.AnalyticsOrderTopUserInput,
) (out model.AnalyticsOrderTopUserOutput, err error) {
	err = dao.OrderBase.Ctx(ctx).
		Fields("trade_order_base.buyer_store_id", "SUM(trade_order_base.order_payment_amount) AS total_order_amount", "shop_store_base.store_name").
		InnerJoin("shop_store_base", "trade_order_base.buyer_store_id = shop_store_base.store_id").
		WhereGTE(dao.OrderBase.Columns().CreatedAt, in.StartTime).
		WhereLT(dao.OrderBase.Columns().CreatedAt, in.EndTime).
		Group("trade_order_base.buyer_store_id", "shop_store_base.store_name").
		OrderDesc("total_order_amount").Limit(10).Scan(&out)
	return
}
