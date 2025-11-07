package pt

import (
	"context"
	"yinglianai.com/utility/core/ml"

	"github.com/gogf/gf/v2/util/gconv"
	"yinglianai.com/api/pt"
	"yinglianai.com/internal/model/do"
	"yinglianai.com/internal/service"
)

var (
	YlProductTag = cYlProductTag{}
)

type cYlProductTag struct{}

// =================== 管理端使用 =========================

func (c *cYlProductTag) List(ctx context.Context, req *pt.YlPtTagListReq) (res *pt.YlPtTagListRes, err error) {
	input := do.ProductTagListInput{}
	if err := gconv.Scan(req, &input); err != nil {
		return nil, err
	}

	if err := ml.ConvertReqToInputWhere(req, &input.Where, &input.WhereExt); err != nil {
		return nil, err
	}

	var result, errSrv = service.ProductTag().List(ctx, &input)

	if errSrv != nil {
		return nil, errSrv
	}
	if err := gconv.Struct(result, &res); err != nil {
		return nil, err
	}

	return
}

// Add 新增菜单
func (c *cYlProductTag) Add(ctx context.Context, req *pt.YlPtTagAddReq) (res *pt.YlPtTagEditRes, err error) {

	input := do.ProductTag{}
	if err := gconv.Scan(req, &input); err != nil {
		return nil, err
	}

	var result, errSrv = service.ProductTag().Add(ctx, &input)
	//var result, error = service.ProductTag().Edit(ctx, req)

	if errSrv != nil {
		return nil, errSrv
	}

	res = &pt.YlPtTagEditRes{
		ProductTagId: result,
	}

	return
}

// Edit 编辑菜单
func (c *cYlProductTag) Edit(ctx context.Context, req *pt.YlPtTagEditReq) (res *pt.YlPtTagEditRes, err error) {

	input := do.ProductTag{}
	if err := gconv.Scan(req, &input); err != nil {
		return nil, err
	}

	var result, errSrv = service.ProductTag().Edit(ctx, &input)
	//var result, error = service.ProductTag().Edit(ctx, req)

	if errSrv != nil {
		return nil, errSrv
	}

	res = &pt.YlPtTagEditRes{
		ProductTagId: result,
	}

	return
}

// Remove 删除菜单
func (c *cYlProductTag) Remove(ctx context.Context, req *pt.YlPtTagRemoveReq) (res *pt.YlPtTagRemoveRes, err error) {

	var _, errSrv = service.ProductTag().Remove(ctx, req.ProductTagId)

	if errSrv != nil {
		return nil, errSrv
	}

	res = &pt.YlPtTagRemoveRes{}

	return
}
