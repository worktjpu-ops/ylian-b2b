package shop

import (
	"context"

	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"yinglianai.com/internal/model"
	"yinglianai.com/utility/code"

	"github.com/gogf/gf/v2/util/gconv"
	"yinglianai.com/api/shop"
	"yinglianai.com/internal/dao"
	"yinglianai.com/internal/model/do"
	"yinglianai.com/internal/service"
	"yinglianai.com/utility/core/ml"
)

var (
	BuyerInvoice = cBuyerInvoice{}
)

type cBuyerInvoice struct{}

// List 用户发票表
func (c *cBuyerInvoice) List(ctx context.Context, req *shop.BuyerInvoiceListReq) (res *shop.BuyerInvoiceListRes, err error) {
	var input = &model.StoreInvoiceListInput{
		Where: do.StoreInvoice{
			StoreId: service.BizCtx().GetStoreId(ctx),
		},
		BaseList: ml.BaseList{Sidx: dao.StoreInvoice.Columns().CreatedAt, Sort: "DESC"},
	}
	errConv := ml.ConvertReqToInputWhere(req, &input.Where, &input.WhereExt)
	if errConv != nil {
		return nil, errConv
	}

	result, errList := service.StoreInvoice().List(ctx, input)

	if errList != nil {
		return nil, errList
	}

	res = &shop.BuyerInvoiceListRes{}
	errStruct := gconv.Struct(result, res)
	if errStruct != nil {
		return nil, errStruct
	}

	return res, err
}

// Get 通过ud_id查询用户发票表
func (c *cBuyerInvoice) Get(ctx context.Context, req *shop.BuyerInvoiceGetReq) (*shop.BuyerInvoiceGetRes, error) {
	userInvoice, err := service.StoreInvoice().Get(ctx, req.InvoiceId)
	if err != nil {
		return nil, err
	}

	if service.BizCtx().GetStoreId(ctx) != uint(userInvoice.StoreId) {
		return nil, gerror.New("该发票不属于当前店铺")
	}
	res := &shop.BuyerInvoiceGetRes{}
	errStruct := gconv.Struct(userInvoice, res)
	if errStruct != nil {
		return nil, errStruct
	}
	return res, nil
}

// Add 添加用户发票表
func (c *cBuyerInvoice) Add(ctx context.Context, req *shop.BuyerInvoiceAddReq) (*shop.BuyerInvoiceAddRes, error) {
	userInvoice := &do.StoreInvoice{}
	errConv := gconv.Struct(req, userInvoice)
	if errConv != nil {
		return nil, errConv
	}

	userInvoice.UserId = service.BizCtx().GetUserId(ctx)
	userInvoice.StoreId = service.BizCtx().GetStoreId(ctx)
	err := service.StoreInvoice().Add(ctx, userInvoice)
	if err != nil {
		return nil, err
	}

	return &shop.BuyerInvoiceAddRes{}, nil
}

// Edit 编辑用户发票表
func (c *cBuyerInvoice) Edit(ctx context.Context, req *shop.BuyerInvoiceEditReq) (*shop.BuyerInvoiceEditRes, error) {
	ids := []int64{req.InvoiceId}
	if errCheck := c.check(ctx, ids); errCheck != nil {
		return nil, errCheck
	}

	userInvoice := &do.StoreInvoice{}
	errConv := gconv.Struct(req, userInvoice)
	if errConv != nil {
		return nil, errConv
	}
	userInvoice.UserId = service.BizCtx().GetUserId(ctx)
	err := service.StoreInvoice().Edit(ctx, userInvoice)
	if err != nil {
		return nil, err
	}

	return &shop.BuyerInvoiceEditRes{}, nil
}

// Remove 通过ud_id删除用户发票表
func (c *cBuyerInvoice) Remove(ctx context.Context, req *shop.BuyerInvoiceRemoveReq) (*shop.BuyerInvoiceRemoveRes, error) {

	if errCheck := c.check(ctx, req.Ids); errCheck != nil {
		return nil, errCheck
	}

	err := service.StoreInvoice().Remove(ctx, req.Ids)
	if err != nil {
		return nil, err
	}

	return &shop.BuyerInvoiceRemoveRes{}, nil
}

func (c *cBuyerInvoice) check(ctx context.Context, ids []int64) error {
	in := model.StoreInvoiceListInput{
		Where: do.StoreInvoice{StoreId: service.BizCtx().GetStoreId(ctx)},
		BaseList: ml.BaseList{
			WhereExt: []*ml.WhereExt{
				{
					Column: dao.StoreInvoice.Columns().InvoiceId,
					Val:    ids,
					Symbol: ml.IN,
				},
			},
		},
	}
	ret, errFind := service.StoreInvoice().Find(ctx, &in)
	if errFind != nil {
		g.Log().Error(ctx, errFind, ret)
		return gerror.New("查询失败")
	}
	if len(ret) != len(ids) {
		return gerror.NewCode(code.AuthNoDataWPerm)
	}

	return nil
}
