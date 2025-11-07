package shop

import (
	"context"
	"github.com/gogf/gf/v2/util/gconv"
	"yinglianai.com/internal/model"

	"yinglianai.com/api/shop"
	"yinglianai.com/internal/service"
)

var (
	BuyerUserProductBrowse = cBuyerUserProductBrowse{}
)

type cBuyerUserProductBrowse struct{}

// List 商品浏览历史表-SPU-不应该直接存数据库-分页列表查询
func (c *cBuyerUserProductBrowse) List(ctx context.Context, req *shop.UserProductBrowseListReq) (res *shop.UserProductBrowseListRes, err error) {
	input := &model.UserProductBrowseListInput{}
	if err := gconv.Scan(req, input); err != nil {
		return nil, err
	}
	input.BrowseUserId = service.BizCtx().GetUserId(ctx)
	// 获取浏览历史列表
	browseResList, errSrv := service.UserProductBrowse().GetList(ctx, input)
	if errSrv != nil {
		return nil, errSrv
	}
	if err := gconv.Scan(browseResList, &res); err != nil {
		return nil, err
	}

	return res, nil
}
