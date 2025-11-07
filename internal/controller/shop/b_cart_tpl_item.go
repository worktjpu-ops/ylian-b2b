package shop

import (
	"context"

	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/util/gconv"
	"yinglianai.com/api/shop"
	"yinglianai.com/internal/dao"
	"yinglianai.com/internal/model"
	"yinglianai.com/internal/model/do"
	"yinglianai.com/internal/service"
	"yinglianai.com/utility/code"
	"yinglianai.com/utility/core/ml"
)

var (
	BuyerCartTplItem = cBuyerCartTplItem{}
)

type cBuyerCartTplItem struct{}

// Add	添加模板
func (c *cBuyerCartTplItem) Add(ctx context.Context, req *shop.BuyerCartTplItemAddReq) (res *shop.BuyerCartTplItemAddRes, err error) {
	user := service.BizCtx().GetUser(ctx)

	input := make([]*do.StoreCartTplItem, 0, len(req.Items))

	if errScan := gconv.Scan(req.Items, &input); errScan != nil {
		return nil, errScan
	}
	for i := range input {
		input[i].BuyerId = user.UserId
		input[i].BuyerStoreId = user.StoreId
		input[i].TplId = req.TplId
	}

	var errSrv = service.StoreCartTplItem().Add(ctx, input)

	if errSrv != nil {
		return nil, errSrv
	}

	res = &shop.BuyerCartTplItemAddRes{}

	return
}

// Edit	添加模板
func (c *cBuyerCartTplItem) Edit(ctx context.Context, req *shop.BuyerCartTplItemEditReq) (res *shop.BuyerCartTplItemEditRes, err error) {
	user := service.BizCtx().GetUser(ctx)

	ids := make([]int64, 0, len(req.Items))
	for _, v := range req.Items {
		ids = append(ids, v.TplItemId)
	}

	if errCheck := c.check(ctx, ids); errCheck != nil {
		return nil, errCheck
	}

	input := make([]*do.StoreCartTplItem, 0, len(req.Items))
	if errScan := gconv.Scan(req.Items, &input); errScan != nil {
		return nil, errScan
	}
	for i := range input {
		input[i].BuyerId = user.UserId
		input[i].BuyerStoreId = user.StoreId
		input[i].TplId = req.TplId
	}

	var errSrv = service.StoreCartTplItem().Edit(ctx, input)

	if errSrv != nil {
		return nil, errSrv
	}

	res = &shop.BuyerCartTplItemEditRes{}

	return
}

// Remove 删除模板
func (c *cBuyerCartTplItem) Remove(ctx context.Context, req *shop.BuyerCartTplItemRemoveReq) (res *shop.BuyerCartTplItemRemoveRes, err error) {
	res = &shop.BuyerCartTplItemRemoveRes{}

	if errCheck := c.check(ctx, req.Ids); errCheck != nil {
		return nil, errCheck
	}

	var errSrv = service.StoreCartTplItem().Remove(ctx, req.Ids)

	if errSrv != nil {
		return nil, errSrv
	}

	return
}

func (c *cBuyerCartTplItem) check(ctx context.Context, ids []int64) error {
	in := model.StoreCartTplItemListInput{
		Where: do.StoreCartTplItem{BuyerStoreId: service.BizCtx().GetStoreId(ctx)},
		BaseList: ml.BaseList{
			WhereExt: []*ml.WhereExt{
				{
					Column: dao.StoreCartTplItem.Columns().TplItemId,
					Val:    ids,
					Symbol: ml.IN,
				},
			},
		},
	}
	ret, errFind := service.StoreCartTplItem().Find(ctx, &in)
	if errFind != nil {
		g.Log().Error(ctx, errFind, ret)
		return gerror.New("查询失败")
	}
	if len(ret) != len(ids) {
		return gerror.NewCode(code.AuthNoDataWPerm)
	}

	return nil
}

// List 模板列表
func (c *cBuyerCartTplItem) List(ctx context.Context, req *shop.BuyerCartTplItemListReq) (res *shop.BuyerCartTplItemListRes, err error) {
	user := service.BizCtx().GetUser(ctx)

	input := model.StoreCartTplItemListInput{
		BaseList: req.BaseList,
		Where:    do.StoreCartTplItem{BuyerStoreId: user.StoreId},
	}

	var result, errSrv = service.StoreCartTplItem().List(ctx, &input)

	if errSrv != nil {
		return nil, errSrv
	}

	if errScan := gconv.Scan(result, &res); errScan != nil {
		return nil, errScan
	}

	return
}
