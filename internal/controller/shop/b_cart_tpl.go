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
	BuyerCartTpl = cBuyerCartTpl{}
)

type cBuyerCartTpl struct{}

// Add	添加模板
func (c *cBuyerCartTpl) Add(ctx context.Context, req *shop.BuyerCartTplAddReq) (res *shop.BuyerCartTplAddRes, err error) {
	user := service.BizCtx().GetUser(ctx)

	input := do.StoreCartTpl{}

	if errScan := gconv.Scan(req, &input); errScan != nil {
		return nil, errScan
	}

	input.BuyerStoreId = user.StoreId
	input.BuyerId = user.UserId

	var errSrv = service.StoreCartTpl().Add(ctx, &input)

	if errSrv != nil {
		return nil, errSrv
	}

	res = &shop.BuyerCartTplAddRes{}

	return
}

// Edit	添加模板
func (c *cBuyerCartTpl) Edit(ctx context.Context, req *shop.BuyerCartTplEditReq) (res *shop.BuyerCartTplEditRes, err error) {
	user := service.BizCtx().GetUser(ctx)

	ids := []int64{req.TplId}
	if errCheck := c.check(ctx, ids); errCheck != nil {
		return nil, errCheck
	}

	input := do.StoreCartTpl{}
	if errScan := gconv.Scan(req, &input); errScan != nil {
		return nil, errScan
	}
	input.BuyerId = user.UserId
	input.BuyerStoreId = user.StoreId
	var errSrv = service.StoreCartTpl().Edit(ctx, &input)

	if errSrv != nil {
		return nil, errSrv
	}

	res = &shop.BuyerCartTplEditRes{}

	return
}

// Remove 删除模板
func (c *cBuyerCartTpl) Remove(ctx context.Context, req *shop.BuyerCartTplRemoveReq) (res *shop.BuyerCartTplRemoveRes, err error) {
	res = &shop.BuyerCartTplRemoveRes{}

	if errCheck := c.check(ctx, req.Ids); errCheck != nil {
		return nil, errCheck
	}

	var errSrv = service.StoreCartTpl().Remove(ctx, req.Ids)

	if errSrv != nil {
		return nil, errSrv
	}

	return
}

func (c *cBuyerCartTpl) check(ctx context.Context, ids []int64) error {
	in := model.StoreCartTplListInput{
		Where: do.StoreCartTpl{BuyerStoreId: service.BizCtx().GetStoreId(ctx)},
		BaseList: ml.BaseList{
			WhereExt: []*ml.WhereExt{
				{
					Column: dao.StoreCartTpl.Columns().TplId,
					Val:    ids,
					Symbol: ml.IN,
				},
			},
		},
	}
	ret, errFind := service.StoreCartTpl().Find(ctx, &in)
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
func (c *cBuyerCartTpl) List(ctx context.Context, req *shop.BuyerCartTplListReq) (res *shop.BuyerCartTplListRes, err error) {
	user := service.BizCtx().GetUser(ctx)

	input := model.StoreCartTplListInput{
		BaseList: req.BaseList,
		Where:    do.StoreCartTpl{BuyerStoreId: user.StoreId},
	}

	var result, errSrv = service.StoreCartTpl().List(ctx, &input)

	if errSrv != nil {
		return nil, errSrv
	}

	if errScan := gconv.Scan(result, &res); errScan != nil {
		return nil, errScan
	}

	return
}
