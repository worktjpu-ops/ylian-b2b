package shop

import (
	"context"

	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"yinglianai.com/internal/consts"
	"yinglianai.com/internal/dao"
	"yinglianai.com/internal/model"
	"yinglianai.com/utility/code"

	"github.com/gogf/gf/v2/util/gconv"
	"yinglianai.com/api/shop"
	"yinglianai.com/internal/model/do"
	"yinglianai.com/internal/service"
	"yinglianai.com/utility/core/ml"
)

var (
	SellerCustomerAddress = cSellerCustomerAddress{}
)

type cSellerCustomerAddress struct{}

// =================== 管理端使用 =========================

func (c *cSellerCustomerAddress) Detail(ctx context.Context, req *shop.SellerCustomerAddressReq) (res *shop.SellerCustomerAddressRes, err error) {
	input := do.StoreShippingAddressListInput{}

	input.Where.SsId = req.Id
	input.Where.SsType = consts.SS_TYPE_CUSTOMER_DELIVERY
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

func (c *cSellerCustomerAddress) DefaultShippingAddress(ctx context.Context, req *shop.SellerDefaultCustomerAddressReq) (res *shop.SellerDefaultShippingAddressRes, err error) {
	input := do.StoreShippingAddressListInput{}

	input.Where.SsIsDefault = true
	input.Where.SsType = consts.SS_TYPE_CUSTOMER_DELIVERY
	input.Where.StoreId = service.BizCtx().GetStoreId(ctx)
	input.Where.CustomerId = req.BuyerStoreId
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

func (c *cSellerCustomerAddress) List(ctx context.Context, req *shop.SellerCustomerAddressListReq) (res *shop.SellerCustomerAddressListRes, err error) {
	input := model.StoreAddressListInput{}

	if errScan := gconv.Scan(req, &input); errScan != nil {
		return nil, errScan
	}

	input.SsType = consts.SS_TYPE_CUSTOMER_DELIVERY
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
func (c *cSellerCustomerAddress) Add(ctx context.Context, req *shop.SellerCustomerAddressAddReq) (res *shop.SellerCustomerAddressEditRes, err error) {
	// 店铺是否审核通过
	if errState := service.StoreInfo().IsCertPassed(ctx, service.BizCtx().GetStoreId(ctx)); errState != nil {
		return nil, errState
	}
	input := do.StoreShippingAddress{}
	if errScan := gconv.Scan(req, &input); errScan != nil {
		return nil, errScan
	}
	input.SsType = consts.SS_TYPE_CUSTOMER_DELIVERY
	input.StoreId = service.BizCtx().GetStoreId(ctx)
	input.CustomerId = req.CustomerId

	var result, errAdd = service.StoreShippingAddress().Add(ctx, &input)

	if errAdd != nil {
		return nil, errAdd
	}

	res = &shop.SellerCustomerAddressEditRes{
		SsId: result,
	}

	return
}

// Edit 编辑地址
func (c *cSellerCustomerAddress) Edit(ctx context.Context, req *shop.SellerCustomerAddressEditReq) (res *shop.SellerCustomerAddressEditRes, err error) {
	// 店铺是否审核通过
	if errState := service.StoreInfo().IsCertPassed(ctx, service.BizCtx().GetStoreId(ctx)); errState != nil {
		return nil, errState
	}
	ids := []int64{req.SsId}
	if errCheck := c.check(ctx, ids); errCheck != nil {
		return nil, errCheck
	}

	input := do.StoreShippingAddress{}
	errScan := gconv.Scan(req, &input)
	if errScan != nil {
		return nil, errScan
	}

	input.SsType = consts.SS_TYPE_CUSTOMER_DELIVERY
	var result, errEdit = service.StoreShippingAddress().Edit(ctx, &input)

	if errEdit != nil {
		return nil, errEdit
	}

	res = &shop.SellerCustomerAddressEditRes{
		SsId: result,
	}

	return
}

// Remove 删除地址
func (c *cSellerCustomerAddress) Remove(ctx context.Context, req *shop.SellerCustomerAddressRemoveReq) (res *shop.SellerCustomerAddressRemoveRes, err error) {
	// 店铺是否审核通过
	if errState := service.StoreInfo().IsCertPassed(ctx, service.BizCtx().GetStoreId(ctx)); errState != nil {
		return nil, errState
	}
	if errCheck := c.check(ctx, req.Ids); errCheck != nil {
		return nil, errCheck
	}
	var _, errRemove = service.StoreShippingAddress().Remove(ctx, req.Ids)

	if errRemove != nil {
		return nil, errRemove
	}

	res = &shop.SellerCustomerAddressRemoveRes{}

	return
}

func (c *cSellerCustomerAddress) check(ctx context.Context, ids []int64) error {
	in := do.StoreShippingAddressListInput{
		Where: do.StoreShippingAddress{
			StoreId: service.BizCtx().GetStoreId(ctx),
			SsType:  consts.SS_TYPE_CUSTOMER_DELIVERY,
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
