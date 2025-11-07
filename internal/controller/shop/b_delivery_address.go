package shop

import (
	"context"

	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/util/gconv"
	"yinglianai.com/api/shop"
	"yinglianai.com/internal/consts"
	"yinglianai.com/internal/dao"
	"yinglianai.com/internal/model"
	"yinglianai.com/internal/model/do"
	"yinglianai.com/internal/service"
	"yinglianai.com/utility/code"
	"yinglianai.com/utility/core/ml"
)

var (
	BuyerDeliveryAddress = cBuyerDeliveryAddress{}
)

type cBuyerDeliveryAddress struct{}

// =================== 管理端使用 =========================

func (c *cBuyerDeliveryAddress) Detail(ctx context.Context, req *shop.BuyerDeliveryAddressReq) (res *shop.BuyerDeliveryAddressRes, err error) {
	input := do.StoreShippingAddressListInput{}

	input.Where.SsId = req.Id
	input.Where.SsType = consts.SS_TYPE_DELIVERY
	input.Where.StoreId = service.BizCtx().GetStoreId(ctx)
	var result, errList = service.StoreShippingAddress().Find(ctx, &input)

	if errList != nil {
		return nil, errList
	}
	if len(result) > 0 {
		if errScan := gconv.Scan(result[0], &res); errScan != nil {
			return nil, errScan
		}
	}

	return res, nil
}

func (c *cBuyerDeliveryAddress) DefaultDeliveryAddress(ctx context.Context, req *shop.BuyerDefaultDeliveryAddressReq) (res *shop.BuyerDefaultDeliveryAddressRes, err error) {
	input := do.StoreShippingAddressListInput{}

	input.Where.SsIsDefault = true
	input.Where.SsType = consts.SS_TYPE_DELIVERY
	input.Where.StoreId = service.BizCtx().GetStoreId(ctx)
	var result, errList = service.StoreShippingAddress().Find(ctx, &input)
	g.Log().Debug(ctx, result, input, errList)
	if errList != nil {
		return nil, errList
	}
	if len(result) > 0 {
		if errScan := gconv.Scan(result[0], &res); errScan != nil {
			return nil, errScan
		}
	}

	return res, nil
}

func (c *cBuyerDeliveryAddress) List(ctx context.Context, req *shop.BuyerDeliveryAddressListReq) (res *shop.BuyerDeliveryAddressListRes, err error) {
	input := model.StoreAddressListInput{}

	if errScan := gconv.Scan(req, &input); errScan != nil {
		return nil, errScan
	}

	input.SsType = consts.SS_TYPE_DELIVERY
	input.StoreId = service.BizCtx().GetStoreId(ctx)
	var result, errList = service.StoreShippingAddress().GetList(ctx, &input)

	if errList != nil {
		return nil, errList
	}

	if errScan := gconv.Scan(result, &res); errScan != nil {
		return nil, errScan
	}

	return
}

// Add 新增地址
func (c *cBuyerDeliveryAddress) Add(ctx context.Context, req *shop.BuyerDeliveryAddressAddReq) (res *shop.BuyerDeliveryAddressEditRes, err error) {
	res = &shop.BuyerDeliveryAddressEditRes{}

	input := do.StoreShippingAddress{}
	errScan := gconv.Scan(req, &input)
	if errScan != nil {
		return nil, errScan
	}

	input.SsType = consts.SS_TYPE_DELIVERY
	input.StoreId = service.BizCtx().GetStoreId(ctx)
	var _, errAdd = service.StoreShippingAddress().Add(ctx, &input)

	if errAdd != nil {
		return nil, errAdd
	}

	return
}

// Edit 编辑地址
func (c *cBuyerDeliveryAddress) Edit(ctx context.Context, req *shop.BuyerDeliveryAddressEditReq) (res *shop.BuyerDeliveryAddressEditRes, err error) {
	res = &shop.BuyerDeliveryAddressEditRes{}

	ids := []int64{req.SsId}
	if errCheck := c.check(ctx, ids); errCheck != nil {
		return nil, errCheck
	}

	input := do.StoreShippingAddress{}
	errScan := gconv.Scan(req, &input)
	if errScan != nil {
		return nil, errScan
	}

	var _, errEdit = service.StoreShippingAddress().Edit(ctx, &input)

	if errEdit != nil {
		return nil, errEdit
	}

	return
}

// Remove 删除地址
func (c *cBuyerDeliveryAddress) Remove(ctx context.Context, req *shop.BuyerDeliveryAddressRemoveReq) (res *shop.BuyerDeliveryAddressRemoveRes, err error) {
	if errCheck := c.check(ctx, req.Ids); errCheck != nil {
		return nil, errCheck
	}

	var _, errRemove = service.StoreShippingAddress().Remove(ctx, req.Ids)

	if errRemove != nil {
		return nil, errRemove
	}

	res = &shop.BuyerDeliveryAddressRemoveRes{}

	return
}

func (c *cBuyerDeliveryAddress) check(ctx context.Context, ids []int64) error {
	in := do.StoreShippingAddressListInput{
		Where: do.StoreShippingAddress{
			StoreId: service.BizCtx().GetStoreId(ctx),
			SsType:  consts.SS_TYPE_DELIVERY,
		},
		BaseList: ml.BaseList{
			WhereExt: []*ml.WhereExt{
				{
					Column: dao.StoreShippingAddress.Columns().SsId,
					Val:    ids,
					Symbol: ml.IN,
				},
			},
		},
	}
	ret, errFind := service.StoreShippingAddress().Find(ctx, &in)
	if errFind != nil {
		g.Log().Error(ctx, errFind, ret)
		return gerror.New("查询失败")
	}
	if len(ret) != len(ids) {
		return gerror.NewCode(code.AuthNoDataWPerm)
	}
	for _, v := range ret {
		if v.StoreId != service.BizCtx().GetStoreId(ctx) {
			return gerror.NewCode(code.AuthNoDataWPerm)
		}
	}

	return nil
}
