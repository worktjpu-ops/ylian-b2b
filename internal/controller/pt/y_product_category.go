package pt

import (
	"context"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/util/gconv"
	"yinglianai.com/api/pt"
	"yinglianai.com/internal/dao"
	"yinglianai.com/internal/model/do"
	"yinglianai.com/internal/service"
	"yinglianai.com/utility/core/ml"
)

var (
	YlProductCategory = cYlProductCategory{}
)

type cYlProductCategory struct{}

// Tree 树形分类
func (c *cYlProductCategory) Tree(ctx context.Context, req *pt.YlPtCategoryTreeReq) (res pt.YlPtCategoryTreeRes, err error) {
	input := do.ProductCategoryListInput{}
	if err := gconv.Scan(req, &input); err != nil {
		return nil, err
	}

	if !g.IsEmpty(req.Search) {
		input.WhereLike = append(input.WhereLike, &ml.WhereExt{
			Column: dao.ProductCategory.Columns().CategoryName,
			Val:    "%" + req.Search + "%",
			Symbol: ml.LIKE,
		})
	}
	var result, errSrv = service.ProductCategory().GetTree(ctx, &input, 0)

	if errSrv != nil {
		return nil, errSrv
	}

	if err := gconv.Scan(result, &res); err != nil {
		return nil, err
	}

	return
}

// List 分类列表
func (c *cYlProductCategory) List(ctx context.Context, req *pt.YlPtCategoryListReq) (res *pt.YlPtCategoryListRes, err error) {
	input := do.ProductCategoryListInput{}
	if err := gconv.Scan(req, &input); err != nil {
		return nil, err
	}
	errConvert := ml.ConvertReqToInputWhere(req, &input.Where, &input.WhereExt)
	if errConvert != nil {
		return nil, errConvert
	}

	var result, errSrv = service.ProductCategory().List(ctx, &input)

	if errSrv != nil {
		return nil, errSrv
	}

	if err := gconv.Scan(result, &res); err != nil {
		return nil, err
	}

	return
}

// Add 新增分类
func (c *cYlProductCategory) Add(ctx context.Context, req *pt.YlPtCategoryAddReq) (res *pt.YlPtCategoryEditRes, err error) {

	input := do.ProductCategory{}
	if err := gconv.Scan(req, &input); err != nil {
		return nil, err
	}

	var result, errSrv = service.ProductCategory().Add(ctx, &input)

	if errSrv != nil {
		return nil, errSrv
	}

	res = &pt.YlPtCategoryEditRes{
		CategoryId: result,
	}

	return
}

// Edit 编辑分类
func (c *cYlProductCategory) Edit(ctx context.Context, req *pt.YlPtCategoryEditReq) (res *pt.YlPtCategoryEditRes, err error) {

	input := do.ProductCategory{}
	if err := gconv.Scan(req, &input); err != nil {
		return nil, err
	}

	var result, errSrv = service.ProductCategory().Edit(ctx, &input)

	if errSrv != nil {
		return nil, errSrv
	}

	res = &pt.YlPtCategoryEditRes{
		CategoryId: result,
	}

	return
}

// EditState 编辑分类
func (c *cYlProductCategory) EditState(ctx context.Context, req *pt.YlPtCategoryEditStateReq) (res *pt.YlPtCategoryEditStateRes, err error) {
	input := do.ProductCategory{}
	if err := gconv.Scan(req, &input); err != nil {
		return nil, err
	}
	var result, errSrv = service.ProductCategory().Edit(ctx, &input)

	if errSrv != nil {
		return nil, errSrv
	}

	res = &pt.YlPtCategoryEditStateRes{
		CategoryId: result,
	}

	return
}

// Remove 删除分类
func (c *cYlProductCategory) Remove(ctx context.Context, req *pt.YlPtCategoryRemoveReq) (res *pt.YlPtCategoryRemoveRes, err error) {
	var _, errSrv = service.ProductCategory().Remove(ctx, req.CategoryId)

	if errSrv != nil {
		return nil, errSrv
	}

	res = &pt.YlPtCategoryRemoveRes{}

	return
}

//func (c *cYlProductCategory) Attr(ctx context.Context, req *pt.YlPtProductAttrReq) (res *pt.YlPtProductAttrRes, err error) {
//	result, errSrv := service.ProductBase().GetAttr(ctx, req.CategoryId)

//	if errSrv != nil {
//		err = errSrv
//	}

//	if errScan := gconv.Scan(result, &res); errScan != nil {
//		g.Log().Error(ctx, errScan)
//	}

//	return
//}
