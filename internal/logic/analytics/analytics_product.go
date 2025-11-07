package analytics

import (
	"context"
	"fmt"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/util/gconv"
	"yinglianai.com/internal/dao"
	"yinglianai.com/internal/model"
	"yinglianai.com/internal/service"
)

type sAnalyticsProduct struct{}

func init() {
	service.RegisterAnalyticsProduct(NewAnalyticsProduct())
}

func NewAnalyticsProduct() *sAnalyticsProduct {
	return &sAnalyticsProduct{}
}

// 获取商品数量
func (s *sAnalyticsProduct) GetProductNum(ctx context.Context, input *model.AnalyticsProductInput) (*model.AnalyticsNumOutput, error) {
	topRes := &model.AnalyticsNumOutput{}

	// 获取当前周期内数据
	currentProductNum, err := dao.AnalyticsProduct.GetProductNum(ctx, input)
	if err != nil {
		return nil, err
	}
	if currentProductNum != nil {
		topRes.Current = currentProductNum
	}

	// 上个周期
	preInput := &model.AnalyticsProductInput{}
	gconv.Struct(input, preInput)

	if input.Stime > 0 && input.Etime > 0 {
		preInput.Stime = input.Stime - (input.Etime - input.Stime)
		preInput.Etime = input.Stime

		preProductNum, err := dao.AnalyticsProduct.GetProductNum(ctx, preInput)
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
