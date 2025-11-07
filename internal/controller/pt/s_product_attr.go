package pt

import (
	"context"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/util/gconv"
	"yinglianai.com/api/pt"
	"yinglianai.com/internal/model"
	"yinglianai.com/internal/model/do"
	"yinglianai.com/internal/service"
)

var (
	SellerProductAttr = cSellerProductAttr{}
)

type cSellerProductAttr struct{}

// CategoryTree 商品分类树
func (c *cSellerProductAttr) CategoryTree(ctx context.Context, req *pt.SellerPtCategoryTreeReq) (res pt.SellerPtCategoryTreeRes, err error) {
	input := do.ProductCategoryListInput{}
	errScan := gconv.Scan(req, &input)
	if errScan != nil {
		return nil, errScan
	}

	if !g.IsEmpty(req.CategoryName) {
		input.Where.CategoryName = req.CategoryName
	}

	input.Where.CategoryIsEnable = true

	var result, errGet = service.ProductCategory().GetTree(ctx, &input, req.CategoryParentId)

	if errGet != nil {
		return nil, errGet
	}

	if errScan2 := gconv.Scan(result, &res); errScan2 != nil {
		return nil, errScan2
	}

	if g.IsEmpty(res) {
		res = make([]*model.CategoryTreeNode, 0)
	}

	return
}

func (c *cSellerProductAttr) Attr(ctx context.Context, req *pt.SellerProductAttrReq) (res *pt.SellerProductAttrRes, err error) {
	result, errSrv := service.ProductBase().GetAttr(ctx, req.CategoryId)

	if errSrv != nil {
		err = errSrv
	}

	if errScan := gconv.Scan(result, &res); errScan != nil {
		g.Log().Error(ctx, errScan)
	}

	return
}
func (c *cSellerProductAttr) UnitSelectList(ctx context.Context, req *pt.SellerPtUnitSelectReq) (res *pt.SellerPtUnitSelectRes, err error) {
	input := &model.SellerPtUnitInput{}
	errScan := gconv.Scan(req, &input)
	if errScan != nil {
		return nil, errScan
	}

	result, errSrv := service.ProductUnit().GetSelectList(ctx, input)

	if errSrv != nil {
		err = errSrv
	}

	res = (*pt.SellerPtUnitSelectRes)(&result)

	return
}

func (c *cSellerProductAttr) SpecItemSelectList(ctx context.Context, req *pt.SellerPtSpecItemSelectReq) (res *pt.SellerPtSpecItemSelectRes, err error) {
	input := &model.SellerPtSpecItemInput{}
	errScan := gconv.Scan(req, &input)
	if errScan != nil {
		return nil, errScan
	}

	result, errSrv := service.ProductSpecItem().GetSelectListForSeller(ctx, input)

	if errSrv != nil {
		err = errSrv
	}

	res = (*pt.SellerPtSpecItemSelectRes)(&result)

	return
}

func (c *cSellerProductAttr) GenSeq(ctx context.Context, req *pt.SellerPtGenSeqReq) (res *pt.SellerPtGenSeqRes, err error) {

	result, errSrv := service.ProductItem().GenPtSeq(ctx, req.Num)
	if errSrv != nil {
		return nil, errSrv
	}
	res = (*pt.SellerPtGenSeqRes)(&result)
	return res, nil
}

func (c *cSellerProductAttr) CheckSeqUniq(ctx context.Context, req *pt.SellerPtCheckSeqReq) (res *pt.SellerPtCheckSeqRes, err error) {
	result, errSrv := service.ProductItem().CheckPtSeq(ctx, service.BizCtx().GetStoreId(ctx), req.SeqList)
	if errSrv != nil {
		return nil, errSrv
	}
	res = (*pt.SellerPtCheckSeqRes)(&result)
	return res, nil
}
