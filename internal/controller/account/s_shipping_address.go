package account

import (
	"context"

	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"yinglianai.com/api/account"
	"yinglianai.com/internal/consts"
	"yinglianai.com/internal/dao"
	"yinglianai.com/utility/code"

	"github.com/gogf/gf/v2/util/gconv"
	"yinglianai.com/internal/model/do"
	"yinglianai.com/internal/service"
	"yinglianai.com/utility/core/ml"
)

var (
	SellerShippingAddress = cSellerShippingAddress{}
)

type cSellerShippingAddress struct{}

// =================== 管理端使用 =========================

func (c *cSellerShippingAddress) Detail(ctx context.Context, req *account.SellerShippingAddressReq) (res *account.SellerShippingAddressRes, err error) {
	input := do.UserDeliveryAddressListInput{}

	input.Where.SsId = req.Id
	input.Where.SsType = consts.SS_TYPE_SHIPPING
	input.Where.UserId = service.BizCtx().GetUserId(ctx)
	var result, errList = service.UserDeliveryAddress().Find(ctx, &input)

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

func (c *cSellerShippingAddress) DefaultShippingAddress(ctx context.Context, req *account.SellerDefaultShippingAddressReq) (res *account.SellerDefaultShippingAddressRes, err error) {
	input := do.UserDeliveryAddressListInput{}

	input.Where.SsIsDefault = true
	input.Where.SsType = consts.SS_TYPE_SHIPPING
	input.Where.UserId = service.BizCtx().GetUserId(ctx)
	var result, errList = service.UserDeliveryAddress().Find(ctx, &input)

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

func (c *cSellerShippingAddress) List(ctx context.Context, req *account.SellerShippingAddressListReq) (res *account.SellerShippingAddressListRes, err error) {
	input := do.UserDeliveryAddressListInput{}

	if errScan := gconv.Scan(req, &input); errScan != nil {
		return nil, errScan
	}

	errConvert := ml.ConvertReqToInputWhere(req, &input.Where, &input.WhereExt)
	if errConvert != nil {
		return nil, errConvert
	}
	input.Where.SsType = consts.SS_TYPE_SHIPPING
	input.Where.UserId = service.BizCtx().GetUserId(ctx)
	var result, errList = service.UserDeliveryAddress().List(ctx, &input)

	if errList != nil {
		return nil, errList
	}

	if errScan := gconv.Scan(result, &res); errScan != nil {
		return nil, errScan
	}

	return
}

// Add 新增地址
func (c *cSellerShippingAddress) Add(ctx context.Context, req *account.SellerShippingAddressAddReq) (res *account.SellerShippingAddressEditRes, err error) {
	input := do.UserDeliveryAddress{}
	errScan := gconv.Scan(req, &input)
	if errScan != nil {
		return nil, errScan
	}
	input.SsType = consts.SS_TYPE_SHIPPING
	input.UserId = service.BizCtx().GetUserId(ctx)

	var result, errAdd = service.UserDeliveryAddress().Add(ctx, &input)

	if errAdd != nil {
		return nil, errAdd
	}

	res = &account.SellerShippingAddressEditRes{
		SsId: result,
	}

	return
}

// Edit 编辑地址
func (c *cSellerShippingAddress) Edit(ctx context.Context, req *account.SellerShippingAddressEditReq) (res *account.SellerShippingAddressEditRes, err error) {
	ids := []int64{req.SsId}
	if errCheck := c.check(ctx, ids); errCheck != nil {
		return nil, errCheck
	}

	input := do.UserDeliveryAddress{}
	errScan := gconv.Scan(req, &input)
	if errScan != nil {
		return nil, errScan
	}

	input.SsType = consts.SS_TYPE_SHIPPING
	var result, errEdit = service.UserDeliveryAddress().Edit(ctx, &input)

	if errEdit != nil {
		return nil, errEdit
	}

	res = &account.SellerShippingAddressEditRes{
		SsId: result,
	}

	return
}

// Remove 删除地址
func (c *cSellerShippingAddress) Remove(ctx context.Context, req *account.SellerShippingAddressRemoveReq) (res *account.SellerShippingAddressRemoveRes, err error) {
	if errCheck := c.check(ctx, req.Ids); errCheck != nil {
		return nil, errCheck
	}
	var _, errRemove = service.UserDeliveryAddress().Remove(ctx, req.Ids)

	if errRemove != nil {
		return nil, errRemove
	}

	res = &account.SellerShippingAddressRemoveRes{}

	return
}

func (c *cSellerShippingAddress) check(ctx context.Context, ids []int64) error {
	in := do.UserDeliveryAddressListInput{
		Where: do.UserDeliveryAddress{
			UserId: service.BizCtx().GetUserId(ctx),
			SsType: consts.SS_TYPE_SHIPPING,
		},
		BaseList: ml.BaseList{
			WhereExt: []*ml.WhereExt{
				{
					Column: dao.UserDeliveryAddress.Columns().SsId,
					Val:    ids,
					Symbol: ml.IN,
				},
			},
		},
	}
	ret, errFind := service.UserDeliveryAddress().Find(ctx, &in)
	if errFind != nil {
		g.Log().Error(ctx, errFind, ret)
		return gerror.New("查询失败")
	}
	if len(ret) != len(ids) {
		return gerror.NewCode(code.AuthNoDataWPerm)
	}
	for _, v := range ret {
		if v.UserId != service.BizCtx().GetUserId(ctx) {
			return gerror.NewCode(code.AuthNoDataWPerm)
		}
	}

	return nil
}
