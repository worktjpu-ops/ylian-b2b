package shop

import (
	"context"

	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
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
	SellerTag = cSellerTag{}
)

type cSellerTag struct{}

func (c *cSellerTag) List(ctx context.Context, req *shop.SellerTagListReq) (res *shop.SellerTagListRes, err error) {
	input := model.SellerTagListInput{}
	if errScan := gconv.Scan(req, &input); errScan != nil {
		return nil, errScan
	}
	input.StoreId = service.BizCtx().GetStoreId(ctx)

	var result, errList = service.StoreTag().GetListForSeller(ctx, &input)
	if errList != nil {
		return nil, errList
	}
	if errScan := gconv.Scan(result, &res); errScan != nil {
		return nil, errScan
	}

	return res, nil
}

func (c *cSellerTag) Detail(ctx context.Context, req *shop.SellerTagDetailReq) (res *shop.SellerTagDetailRes, err error) {
	var result, errList = service.StoreTag().GetTagDetail(ctx, service.BizCtx().GetStoreId(ctx), req.TagId)
	if errList != nil {
		return nil, errList
	}
	if result == nil {
		return nil, nil
	}
	res = (*shop.SellerTagDetailRes)(result)

	return res, nil
}
func (c *cSellerTag) Add(ctx context.Context, req *shop.SellerTagAddReq) (res *shop.SellerTagAddRes, err error) {
	// 店铺是否审核通过
	if errState := service.StoreInfo().IsCertPassed(ctx, service.BizCtx().GetStoreId(ctx)); errState != nil {
		return nil, errState
	}

	input := model.SellerTagAdd{}
	if errScan := gconv.Scan(req, &input); errScan != nil {
		return nil, errScan
	}
	input.StoreId = service.BizCtx().GetStoreId(ctx)
	input.SellerId = uint64(service.BizCtx().GetUserId(ctx))

	var result, errAdd = service.StoreTag().Add(ctx, &input)
	if errAdd != nil {
		return nil, errAdd
	}

	res = &shop.SellerTagAddRes{
		TagId: result,
	}

	return res, nil
}

func (c *cSellerTag) Edit(ctx context.Context, req *shop.SellerTagEditReq) (res *shop.SellerTagEditRes, err error) {
	// 店铺是否审核通过
	if errState := service.StoreInfo().IsCertPassed(ctx, service.BizCtx().GetStoreId(ctx)); errState != nil {
		return nil, errState
	}

	if errCheck := c.check(ctx, []uint64{req.TagId}); errCheck != nil {
		return nil, errCheck
	}

	input := model.SellerTagEdit{}
	if errScan := gconv.Scan(req, &input); errScan != nil {
		return nil, errScan
	}
	input.StoreId = service.BizCtx().GetStoreId(ctx)
	input.SellerId = uint64(service.BizCtx().GetUserId(ctx))
	var _, errEdit = service.StoreTag().Edit(ctx, &input)

	if errEdit != nil {
		return nil, errEdit
	}

	res = &shop.SellerTagEditRes{}

	return res, nil
}

func (c *cSellerTag) Remove(ctx context.Context, req *shop.SellerTagRemoveReq) (res *shop.SellerTagRemoveRes, err error) {
	// 店铺是否审核通过
	if errState := service.StoreInfo().IsCertPassed(ctx, service.BizCtx().GetStoreId(ctx)); errState != nil {
		return nil, errState
	}

	if errCheck := c.check(ctx, req.Ids); errCheck != nil {
		return nil, errCheck
	}
	var _, errRemove = service.StoreTag().Remove(ctx, req.Ids)

	if errRemove != nil {
		return nil, errRemove
	}

	res = &shop.SellerTagRemoveRes{}

	return res, nil
}

func (c *cSellerTag) State(ctx context.Context, req *shop.SellerTagStateReq) (res *shop.SellerTagStateRes, err error) {
	// 店铺是否审核通过
	if errState := service.StoreInfo().IsCertPassed(ctx, service.BizCtx().GetStoreId(ctx)); errState != nil {
		return nil, errState
	}

	if errCheck := c.check(ctx, req.Ids); errCheck != nil {
		return nil, errCheck
	}
	var _, errRemove = service.StoreTag().UpdateState(ctx, req.Ids, model.TagStateEnum(req.TagState))

	if errRemove != nil {
		return nil, errRemove
	}

	res = &shop.SellerTagStateRes{}

	return res, nil
}
func (c *cSellerTag) FreeState(ctx context.Context, req *shop.SellerTagFreeStateReq) (res *shop.SellerTagFreeStateRes, err error) {
	// 店铺是否审核通过
	if errState := service.StoreInfo().IsCertPassed(ctx, service.BizCtx().GetStoreId(ctx)); errState != nil {
		return nil, errState
	}

	if errCheck := c.check(ctx, req.Ids); errCheck != nil {
		return nil, errCheck
	}
	var _, errRemove = service.StoreTag().UpdateFreeState(ctx, req.Ids, req.FreeState)

	if errRemove != nil {
		return nil, errRemove
	}

	res = &shop.SellerTagFreeStateRes{}

	return res, nil
}
func (c *cSellerTag) BindTagToCustomer(ctx context.Context, req *shop.SellerBindTagToCustomerReq) (res *shop.SellerBindTagToCustomerRes, err error) {
	// 店铺是否审核通过
	if errState := service.StoreInfo().IsCertPassed(ctx, service.BizCtx().GetStoreId(ctx)); errState != nil {
		return nil, errState
	}

	ids := make([]int64, 0)
	for _, v := range req.TagIds {
		ids = append(ids, gconv.Int64(v))
	}

	var errSrv = service.StoreTag().BindTagToCustomer(ctx, service.BizCtx().GetStoreId(ctx), ids, req.BuyerStoreId)
	if errSrv != nil {
		return nil, errSrv
	}
	res = &shop.SellerBindTagToCustomerRes{}

	return res, nil
}

func (c *cSellerTag) TagCustomer(ctx context.Context, req *shop.SellerTagCustomerReq) (res *shop.SellerTagCustomerRes, err error) {
	input := model.SellerTagCustomerListInput{}
	if errScan := gconv.Scan(req, &input); errScan != nil {
		return nil, errScan
	}
	input.StoreId = service.BizCtx().GetStoreId(ctx)

	var result, errList = service.StoreTag().GetTagCustomerList(ctx, &input)
	if errList != nil {
		return nil, errList
	}

	if errScan := gconv.Scan(result, &res); errScan != nil {
		return nil, errScan
	}

	return
}

func (c *cSellerTag) CustomerTag(ctx context.Context, req *shop.SellerCustomerTagReq) (res *shop.SellerCustomerTagRes, err error) {
	var result, errList = service.StoreTag().GetCustomerTag(ctx, service.BizCtx().GetStoreId(ctx), req.BuyerStoreId)
	if errList != nil {
		return nil, errList
	}
	if result == nil {
		return nil, nil
	}
	res = (*shop.SellerCustomerTagRes)(&result)
	return
}

func (c *cSellerTag) check(ctx context.Context, ids []uint64) error {
	in := do.StoreTagListInput{
		Where: do.StoreTag{
			StoreId: service.BizCtx().GetStoreId(ctx),
		},
		BaseList: ml.BaseList{
			WhereExt: []*ml.WhereExt{
				{
					Column: dao.StoreTag.Columns().TagId,
					Val:    ids,
					Symbol: ml.IN,
				},
			},
		},
	}
	ret, errFind := service.StoreTag().Find(ctx, &in)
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
