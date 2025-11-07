package analytics

import (
	"context"
	"fmt"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/util/gconv"
	"yinglianai.com/internal/dao"
	"yinglianai.com/internal/model"
	"yinglianai.com/internal/service"
	"yinglianai.com/utility/mtime"
)

type sAnalyticsSys struct{}

func init() {
	service.RegisterAnalyticsSys(NewAnalyticsSys())
}

func NewAnalyticsSys() *sAnalyticsSys {
	return &sAnalyticsSys{}
}

// 计算本月访问量，今日访问量，昨日访问量，以及日环比
func (s *sAnalyticsSys) GetVisitor(ctx context.Context) *model.DashboardTopVo {
	topRes := &model.DashboardTopVo{}

	// 获取当日访问量
	stime, etime := mtime.Today()
	todayVisits, err := dao.AnalyticsSys.GetVisitor(ctx, stime, etime)
	topRes.Today = todayVisits

	// 昨日
	stime, etime = mtime.Yesterday()
	yesterdayVisits, err := dao.AnalyticsSys.GetVisitor(ctx, stime, etime)
	if err == nil {
		topRes.Yestoday = yesterdayVisits

		// 计算日环比 日环比 = (当日数据 - 前一日数据) / 前一日数据 * 100%
		topRes.Daym2m = 0.0
		if !g.IsEmpty(gconv.Float64(yesterdayVisits)) {
			topRes.Daym2m = fmt.Sprintf("%.2f", (gconv.Float64(todayVisits)-gconv.Float64(yesterdayVisits))/gconv.Float64(yesterdayVisits)*100)
		}
	}

	// 本月
	stime, etime = mtime.Month()
	monthVisits, err := dao.AnalyticsSys.GetVisitor(ctx, stime, etime)
	if err != nil {
		topRes.Month = monthVisits
	}

	return topRes
}

// 获取访问访问者数量
func (s *sAnalyticsSys) GetAccessVisitorNum(ctx context.Context, input *model.AccessItemTimelineInput) *model.AnalyticsNumOutput {
	topRes := &model.AnalyticsNumOutput{}

	// 获取当前周期内数据
	currentProductNum, _ := dao.AnalyticsSys.GetVisitorNum(ctx, input.Stime, input.Etime)
	topRes.Current = currentProductNum

	// 上个周期
	preInput := &model.TimelineInput{}
	gconv.Struct(input, preInput)

	if input.Stime != 0 && input.Etime != 0 {
		preInput.Stime -= input.Etime - input.Stime
		preInput.Etime = input.Stime

		preProductNum, err := dao.AnalyticsSys.GetVisitorNum(ctx, preInput.Stime, preInput.Etime)

		if err == nil {
			topRes.Pre = preProductNum

			// 计算日环比 日环比 = (当日数据 - 前一日数据) / 前一日数据 * 100%
			topRes.Daym2m = 0.0
			if gconv.Float64(preProductNum) != 0 {
				topRes.Daym2m = fmt.Sprintf("%.2f", (gconv.Float64(currentProductNum)-gconv.Float64(preProductNum))/gconv.Float64(preProductNum)*100)
			}
		}
	}

	return topRes
}

// 获取访问数量
func (s *sAnalyticsSys) GetAccessNum(ctx context.Context, input *model.AccessItemTimelineInput) *model.AnalyticsNumOutput {
	topRes := &model.AnalyticsNumOutput{}

	// 获取当前周期内数据
	currentProductNum, _ := dao.AnalyticsSys.GetAccessNum(ctx, input.Stime, input.Etime)
	topRes.Current = currentProductNum

	// 上个周期
	preInput := &model.TimelineInput{}
	gconv.Struct(input, preInput)

	if input.Stime != 0 && input.Etime != 0 {
		preInput.Stime -= input.Etime - input.Stime
		preInput.Etime = input.Stime

		preProductNum, err := dao.AnalyticsSys.GetAccessNum(ctx, preInput.Stime, preInput.Etime)

		if err == nil {
			topRes.Pre = preProductNum

			// 计算日环比 日环比 = (当日数据 - 前一日数据) / 前一日数据 * 100%
			topRes.Daym2m = 0.0
			if gconv.Float64(preProductNum) != 0 {
				topRes.Daym2m = fmt.Sprintf("%.2f", (gconv.Float64(currentProductNum)-gconv.Float64(preProductNum))/gconv.Float64(preProductNum)*100)
			}
		}
	}

	return topRes
}

// 获取访问项目时间线
func (s *sAnalyticsSys) GetAccessItemTimeLine(ctx context.Context, input *model.AccessItemTimelineInput) (out []*model.TimelineOutput, err error) {
	accessItemTimeLine, err := dao.AnalyticsSys.GetAccessItemTimeLine(ctx, input.Stime, input.Etime, input.ItemId)

	if err != nil {
		return nil, err
	}

	gconv.Struct(accessItemTimeLine, &out)

	return
}

// 获取访问项目数量
func (s *sAnalyticsSys) GetAccessItemNum(ctx context.Context, input *model.AccessItemTimelineInput) *model.AnalyticsNumOutput {
	topRes := &model.AnalyticsNumOutput{}

	// 获取当前周期内数据
	currentProductNum, _ := dao.AnalyticsSys.GetAccessItemNum(ctx, input.Stime, input.Etime, input.ItemId)
	topRes.Current = currentProductNum

	// 上个周期
	preInput := &model.AccessItemTimelineInput{}
	gconv.Struct(input, preInput)

	if input.Stime != 0 && input.Etime != 0 {
		preInput.Stime -= input.Etime - input.Stime
		preInput.Etime = input.Stime

		preProductNum, err := dao.AnalyticsSys.GetAccessItemNum(ctx, preInput.Stime, preInput.Etime, preInput.ItemId)

		if err == nil {
			topRes.Pre = preProductNum

			// 计算日环比 日环比 = (当日数据 - 前一日数据) / 前一日数据 * 100%
			topRes.Daym2m = 0.0
			if gconv.Float64(preProductNum) != 0 {
				topRes.Daym2m = fmt.Sprintf("%.2f", (gconv.Float64(currentProductNum)-gconv.Float64(preProductNum))/gconv.Float64(preProductNum)*100)
			}
		}
	}

	return topRes
}

// 获取访问项目用户时间线
func (s *sAnalyticsSys) GetAccessItemUserTimeLine(ctx context.Context, input *model.AccessItemTimelineInput) (out []*model.TimelineOutput, err error) {
	accessItemUserTimeLine, err := dao.AnalyticsSys.GetAccessItemUserTimeLine(ctx, input.Stime, input.Etime, input.ItemId)

	if err != nil {
		return nil, err
	}

	gconv.Struct(accessItemUserTimeLine, &out)

	return
}

// 获取访问物品用户数量
func (s *sAnalyticsSys) GetAccessItemUserNum(ctx context.Context, input *model.AccessItemTimelineInput) *model.AnalyticsNumOutput {
	topRes := &model.AnalyticsNumOutput{}

	// 获取当前周期内数据
	currentProductNum, _ := dao.AnalyticsSys.GetAccessItemUserNum(ctx, input.Stime, input.Etime, input.ItemId)
	topRes.Current = currentProductNum

	// 上个周期
	preInput := &model.TimelineInput{}
	gconv.Struct(input, preInput)

	if input.Stime != 0 && input.Etime != 0 {
		preInput.Stime = input.Stime - (input.Etime - input.Stime)
		preInput.Etime = input.Stime

		preProductNum, err := dao.AnalyticsSys.GetAccessItemUserNum(ctx, input.Stime, input.Etime, input.ItemId)

		if err == nil {
			topRes.Pre = preProductNum

			// 计算日环比 日环比 = (当日数据 - 前一日数据) / 前一日数据 * 100%
			topRes.Daym2m = 0.0
			if gconv.Float64(preProductNum) != 0 {
				topRes.Daym2m = fmt.Sprintf("%.2f", (gconv.Float64(currentProductNum)-gconv.Float64(preProductNum))/gconv.Float64(preProductNum)*100)
			}
		}
	}

	return topRes
}

// 获取访问者时间线
func (s *sAnalyticsSys) GetAccessVisitorTimeLine(ctx context.Context, input *model.TimelineInput) (out []*model.TimelineOutput, err error) {
	accessVisitorTimeLine, err := dao.AnalyticsSys.GetAccessVisitorTimeLine(ctx, input.Stime, input.Etime)

	if err != nil {
		return nil, err
	}

	gconv.Struct(accessVisitorTimeLine, &out)

	return
}

// 列出访问物品
func (s *sAnalyticsSys) ListAccessItem(ctx context.Context, timelineInput *model.AccessItemTimelineInput) (out []*model.AnalyticsAccessItemOutput, err error) {
	accessItem, err := dao.AnalyticsSys.ListAccessItem(ctx, timelineInput)

	if err != nil {
		return nil, err
	}

	gconv.Struct(accessItem, &out)

	return
}
