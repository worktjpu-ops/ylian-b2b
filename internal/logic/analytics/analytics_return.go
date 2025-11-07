package analytics

import (
	"context"
	"fmt"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/util/gconv"
	"yinglianai.com/internal/consts"
	"yinglianai.com/internal/dao"
	"yinglianai.com/internal/model"
	"yinglianai.com/internal/service"
)

type sAnalyticsReturn struct{}

func init() {
	service.RegisterAnalyticsReturn(NewAnalyticsReturn())
}

func NewAnalyticsReturn() *sAnalyticsReturn {
	return &sAnalyticsReturn{}
}

// GetReturnAmountTimeline 获取退单金额时间线
func (s *sAnalyticsReturn) GetReturnAmountTimeline(ctx context.Context, input *model.TimelineInput) (out []*model.TimelineOutput, err error) {
	// 统计没有取消的退单
	var returnStateIds = []uint{
		uint(consts.ReturnStateCustomerSubmit),
		uint(consts.ReturnStateAuditPass),
		uint(consts.ReturnStateAuditReject),
		uint(consts.ReturnStateCustomerCancel),
	}
	returnAmountTimeline, err := dao.AnalyticsReturn.GetReturnAmountTimeline(ctx, input.Stime, input.Etime, returnStateIds)

	if err != nil {
		return nil, err
	}

	gconv.Struct(returnAmountTimeline, &out)

	return
}

// GetReturnNum 获取退单数量
func (s *sAnalyticsReturn) GetReturnNum(ctx context.Context, input *model.AnalyticsReturnInput) (*model.AnalyticsNumOutput, error) {
	topRes := &model.AnalyticsNumOutput{}

	// 统计没有取消的退单
	returnStateIds := []uint{
		uint(consts.ReturnStateCustomerSubmit),
		uint(consts.ReturnStateAuditPass),
		uint(consts.ReturnStateAuditReject),
		uint(consts.ReturnStateCustomerCancel),
	}
	input.ReturnStateId = returnStateIds

	// 获取当前周期内数据
	currentRegNum, err := dao.AnalyticsReturn.GetReturnNum(ctx, input.Stime, input.Etime, input.ReturnStateId)
	if err != nil {
		return nil, err
	}

	if currentRegNum != nil {
		topRes.Current = currentRegNum
	}

	// 上个周期
	preInput := &model.AnalyticsReturnInput{}
	gconv.Struct(input, preInput)

	if !g.IsEmpty(input.Stime) && !g.IsEmpty(input.Etime) {
		preInput.Stime = input.Stime - (input.Etime - input.Stime)
		preInput.Etime = input.Stime

		preRegNum, err := dao.AnalyticsReturn.GetReturnNum(ctx, preInput.Stime, preInput.Etime, preInput.ReturnStateId)
		if err != nil {
			return nil, err
		}

		if !g.IsEmpty(preRegNum) {
			topRes.Pre = preRegNum

			// 计算日环比 日环比 = (当日数据 - 前一日数据) / 前一日数据 * 100%
			topRes.Daym2m = 0.0
			if gconv.Float64(preRegNum) != 0 {
				topRes.Daym2m = fmt.Sprintf("%.2f", (gconv.Float64(currentRegNum)-gconv.Float64(preRegNum))/gconv.Float64(preRegNum)*100)
			}
		}
	}

	return topRes, nil
}

// GetReturnAmount 获取退单金额
func (s *sAnalyticsReturn) GetReturnAmount(ctx context.Context, input *model.AnalyticsReturnInput) (*model.AnalyticsNumOutput, error) {
	topRes := &model.AnalyticsNumOutput{}

	// 统计没有取消的退单
	returnStateIds := []uint{
		uint(consts.ReturnStateCustomerSubmit),
		uint(consts.ReturnStateAuditPass),
		uint(consts.ReturnStateAuditReject),
		uint(consts.ReturnStateCustomerCancel),
	}
	input.ReturnStateId = returnStateIds

	// 获取当前周期内数据
	currentRegNum, err := dao.AnalyticsReturn.GetReturnAmount(ctx, input.Stime, input.Etime, input.ReturnStateId)
	if err != nil {
		return nil, err
	}

	topRes.Current = currentRegNum

	// 上个周期
	preInput := &model.TimelineInput{}
	gconv.Struct(input, preInput)

	if !g.IsEmpty(input.Stime) && !g.IsEmpty(input.Etime) {
		preInput.Stime = input.Stime - (input.Etime - input.Stime)
		preInput.Etime = input.Stime

		preRegNum, err := dao.AnalyticsReturn.GetReturnAmount(ctx, preInput.Stime, preInput.Etime, input.ReturnStateId)
		if err != nil {
			return nil, err
		}

		if !g.IsEmpty(preRegNum) {
			topRes.Pre = preRegNum

			// 计算日环比 日环比 = (当日数据 - 前一日数据) / 前一日数据 * 100%
			topRes.Daym2m = 0.0
			if gconv.Float64(preRegNum) != 0 {
				topRes.Daym2m = fmt.Sprintf("%.2f", (gconv.Float64(currentRegNum)-gconv.Float64(preRegNum))/gconv.Float64(preRegNum)*100)
			}
		}
	}

	return topRes, nil
}

// GetReturnNumTimeline 获取退单数量时间线
func (s *sAnalyticsReturn) GetReturnNumTimeline(ctx context.Context, input *model.TimelineInput) (out []*model.TimelineOutput, err error) {
	// 统计没有取消的退单
	returnStateIds := []uint{
		uint(consts.ReturnStateCustomerSubmit),
		uint(consts.ReturnStateAuditPass),
		uint(consts.ReturnStateAuditReject),
		uint(consts.ReturnStateCustomerCancel),
	}

	returnTimeLine, err := dao.AnalyticsReturn.GetReturnTimeLine(ctx, input.Stime, input.Etime, returnStateIds)

	if err != nil {
		return nil, err
	}

	gconv.Struct(returnTimeLine, &out)

	return
}

// GetReturnItemNumTimeLine 获取退单商品数量时间线
func (s *sAnalyticsReturn) GetReturnItemNumTimeLine(ctx context.Context, input *model.OrderItemNumTimelineInput) (out []*model.TimelineOutput, err error) {
	returnTimeLine, err := dao.AnalyticsReturn.GetReturnItemNumTimeLine(ctx, input)

	if err != nil {
		return nil, err
	}

	gconv.Struct(returnTimeLine, &out)

	return
}

// GetReturnItemNum 获取退单商品数量
func (s *sAnalyticsReturn) GetReturnItemNum(ctx context.Context, input *model.OrderItemNumTimelineInput) (*model.AnalyticsNumOutput, error) {
	topRes := &model.AnalyticsNumOutput{}

	// 获取当前周期内数据
	currentProductNum, err := dao.AnalyticsReturn.GetReturnItemNum(ctx, input)
	if err != nil {
		return nil, err
	}

	if currentProductNum != nil {
		topRes.Current = currentProductNum
	}

	// 上个周期
	preInput := &model.OrderItemNumTimelineInput{}
	gconv.Struct(input, preInput)

	if !g.IsEmpty(input.Stime) && !g.IsEmpty(input.Etime) {
		preInput.Stime = input.Stime - (input.Etime - input.Stime)
		preInput.Etime = input.Stime

		preProductNum, err := dao.AnalyticsReturn.GetReturnItemNum(ctx, preInput)
		if err != nil {
			return nil, err
		}

		if !g.IsEmpty(preProductNum) {
			topRes.Pre = preProductNum

			// 计算日环比 日环比 = (当日数据 - 前一日数据) / 前一日数据 * 100%
			topRes.Daym2m = 0.0
			if gconv.Float64(preProductNum) != 0 {
				topRes.Daym2m = fmt.Sprintf("%.2f", (gconv.Float64(currentProductNum)-gconv.Float64(preProductNum))/gconv.Float64(preProductNum)*100)
			}
		}
	}

	return topRes, nil
}

// ListReturnItemNum 获取退单商品数量列表
func (s *sAnalyticsReturn) ListReturnItemNum(ctx context.Context, input *model.OrderItemNumTimelineInput) (out []*model.AnalyticsOrderItemNumOutput, err error) {
	returnTimeLine, err := dao.AnalyticsReturn.ListReturnItemNum(ctx, input)

	if err != nil {
		return nil, err
	}

	gconv.Struct(returnTimeLine, &out)

	return
}

// GetReturnCustomerNumTimeline 获取退单客户统计
func (s *sAnalyticsReturn) GetReturnCustomerNumTimeline(ctx context.Context, input *model.TimelineInput) (out []*model.TimelineOutput, err error) {
	return
}
