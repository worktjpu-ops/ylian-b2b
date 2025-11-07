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
	BuyerProduct = cBuyerProduct{}
)

type cBuyerProduct struct{}

// ListByBuyer 同行视角
func (c *cBuyerProduct) ListByBuyer(ctx context.Context, req *pt.BuyerPtForBuyerListReq) (res *pt.BuyerPtForBuyerListRes, err error) {

	input := model.BuyerProductBuyerListInput{}
	errScan := gconv.Scan(req, &input)
	if errScan != nil {
		return nil, errScan
	}

	var result, errProduct = service.BuyerProduct().GetListByBuyer(ctx, &input)

	if errProduct != nil {
		return nil, errProduct
	}

	if errScan2 := gconv.Scan(result, &res); errScan2 != nil {
		return nil, errScan2
	}

	return
}

// ListBySeller 供应商视角
func (c *cBuyerProduct) ListBySeller(ctx context.Context, req *pt.BuyerPtForSellerListReq) (res *pt.BuyerPtForSellerListRes, err error) {

	input := model.BuyerProductSellerListInput{}
	errScan := gconv.Scan(req, &input)
	if errScan != nil {
		return nil, errScan
	}

	var result, errProduct = service.BuyerProduct().GetListBySeller(ctx, &input)

	if errProduct != nil {
		return nil, errProduct
	}

	if errScan2 := gconv.Scan(result, &res); errScan2 != nil {
		return nil, errScan2
	}

	return
}

// CategoryTree 商品分类树
func (c *cBuyerProduct) CategoryTree(ctx context.Context, req *pt.BuyerPtCategoryTreeReq) (res pt.BuyerPtCategoryTreeRes, err error) {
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

// SearchFilter 搜索条件
func (c *cBuyerProduct) SearchFilter(ctx context.Context, req *pt.BuyerPtSearchFilterReq) (res *pt.BuyerPtSearchFilterRes, err error) {

	res, err = service.ProductCategory().GetSearchFilter(ctx, req.CategoryId)

	return
}

// SearchHistory 搜素历史
func (c *cBuyerProduct) SearchHistory(ctx context.Context, req *pt.BuyerPtSearchHistoryReq) (res *pt.BuyerPtSearchHistoryRes, err error) {

	res, err = service.UserSearchHistory().GetSearchInfo(ctx)
	return
}

// SearchSuggestion 搜索建议
func (c *cBuyerProduct) SearchSuggestion(ctx context.Context, req *pt.BuyerPtSearchSuggestionReq) (res *pt.BuyerPtSearchSuggestionRes, err error) {
	input := model.SearchSuggestionInput{}

	if errScan := gconv.Scan(req, &input); errScan != nil {
		return nil, errScan
	}
	result, errSrv := service.BuyerProduct().SearchSuggestion(ctx, &input)
	if errSrv != nil {
		return nil, errSrv
	}

	res = &pt.BuyerPtSearchSuggestionRes{}
	if errScan := gconv.Scan(result, &res.Items); errScan != nil {
		return nil, errScan
	}
	return
}

// GroupTree 树形分类
func (c *cBuyerProduct) GroupTree(ctx context.Context, req *pt.BuyerPtGroupTreeReq) (res pt.BuyerPtGroupTreeRes, err error) {
	input := model.GroupTreeInput{}
	if err := gconv.Scan(req, &input); err != nil {
		return nil, err
	}

	//service.StoreCustomer().InjectSellerStoreIdsOfBuyerFromCtx(
	//	ctx,
	//	&input.WhereExt,
	//	dao.ProductGroup.Columns().StoreId,
	//)

	var result, errSrv = service.ProductGroup().GetTree(ctx, &input, 0)
	if errSrv != nil {
		return nil, errSrv
	}

	//对于采购商进入供应商的专有店铺，则只显示二级节点分组（用户定义的）
	level2, errSrv2 := service.ProductGroup().GetProductGroupLevel2Tree(result)
	if errSrv2 != nil {
		return nil, errSrv
	}

	if err := gconv.Scan(level2, &res); err != nil {
		return nil, err
	}

	return
}

// YlMallGroupTree 颖链商城树形分类
func (c *cBuyerProduct) YlMallGroupTree(ctx context.Context, req *pt.BuyerPtGroupYlMallTreeReq) (res pt.BuyerPtGroupYlMallTreeRes, err error) {
	input := model.GroupTreeInput{
		StoreId: 0,
	}
	if err := gconv.Scan(req, &input); err != nil {
		return nil, err
	}

	var result, errSrv = service.ProductGroup().GetTree(ctx, &input, 0)

	if errSrv != nil {
		return nil, errSrv
	}

	if err := gconv.Scan(result, &res); err != nil {
		return nil, err
	}

	return
}

func (c *cBuyerProduct) TagList(ctx context.Context, req *pt.BuyerPtTagListReq) (res *pt.BuyerPtTagListRes, err error) {
	input := model.BuyerPtTagInput{}
	if err := gconv.Scan(req, &input); err != nil {
		return nil, err
	}

	var result, errSrv = service.ProductTag().GetListForBuyer(ctx, &input)

	if errSrv != nil {
		return nil, errSrv
	}
	res = (*pt.BuyerPtTagListRes)(result)

	return
}

// SpuList 商品列表
func (c *cBuyerProduct) SpuList(ctx context.Context, req *pt.BuyerSpuListReq) (res *pt.BuyerSpuListRes, err error) {
	input := model.BuyerSpuListInput{}

	if errScan := gconv.Scan(req, &input); errScan != nil {
		return nil, errScan
	}
	input.BuyerStoreId = service.BizCtx().GetStoreId(ctx)

	var result, errSrv = service.BuyerProduct().GetSpuList(ctx, &input)

	if errSrv != nil {
		err = errSrv
	}

	res = (*pt.BuyerSpuListRes)(result)

	return
}

// SpuDetail 商品信息
func (c *cBuyerProduct) SpuDetail(ctx context.Context, req *pt.BuyerSpuDetailReq) (res *pt.BuyerSpuDetailRes, err error) {

	data, errSrv := service.BuyerProduct().GetSpuDetail(ctx, req.ProductId)
	if errSrv != nil {
		return nil, errSrv
	}
	if errScan := gconv.Scan(data, &res); errScan != nil {
		return nil, errScan
	}

	return res, nil
}
