package pt

import (
	"context"

	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/util/gconv"
	"yinglianai.com/api/pt"
	"yinglianai.com/internal/dao"
	"yinglianai.com/internal/model"
	"yinglianai.com/internal/model/do"
	"yinglianai.com/internal/model/entity"
	"yinglianai.com/internal/service"
	"yinglianai.com/utility/code"
	"yinglianai.com/utility/core/ml"
)

var (
	SellerPtGroup = cSellerPtGroup{}
)

type cSellerPtGroup struct{}

// Tree 树形分类
func (c *cSellerPtGroup) Tree(ctx context.Context, req *pt.SellerPtGroupTreeReq) (res pt.SellerPtGroupTreeRes, err error) {
	input := model.GroupTreeInput{}
	if err := gconv.Scan(req, &input); err != nil {
		return nil, err
	}
	input.StoreId = service.BizCtx().GetStoreId(ctx)

	var result, errSrv = service.ProductGroup().GetTree(ctx, &input, 0)

	if errSrv != nil {
		return nil, errSrv
	}

	if err := gconv.Scan(result, &res); err != nil {
		return nil, err
	}

	return
}

func (c *cSellerPtGroup) GetParent(ctx context.Context, req *pt.SellerPtGroupParentReq) (res pt.SellerPtGroupParentRes, err error) {
	var result, errSrv = service.ProductGroup().GetParentGroup(ctx, req.GroupId)

	if errSrv != nil {
		return nil, errSrv
	}

	res = result

	return res, nil
}

// List 分类列表
func (c *cSellerPtGroup) List(ctx context.Context, req *pt.SellerPtGroupListReq) (res *pt.SellerPtGroupListRes, err error) {
	input := do.ProductGroupListInput{}
	if err := gconv.Scan(req, &input); err != nil {
		return nil, err
	}

	if !g.IsEmpty(req.Search) {
		input.WhereLike = append(input.WhereLike, &ml.WhereExt{
			Column: dao.ProductGroup.Columns().GroupName,
			Val:    "%" + req.Search + "%",
			Symbol: ml.LIKE,
		})
	}
	input.Where.StoreId = service.BizCtx().GetStoreId(ctx)
	input.Order = append(input.Order, &ml.BaseOrder{
		Sort: ml.ORDER_BY_DESC,
		Sidx: dao.ProductGroup.Columns().GroupSort,
	})
	input.Order = append(input.Order, &ml.BaseOrder{
		Sort: input.Sort,
		Sidx: input.Sidx,
	})
	input.Sidx = ""

	var result, errSrv = service.ProductGroup().List(ctx, &input)

	if errSrv != nil {
		return nil, errSrv
	}

	if err := gconv.Scan(result, &res); err != nil {
		return nil, err
	}

	return
}

// Add 新增分类
func (c *cSellerPtGroup) Add(ctx context.Context, req *pt.SellerPtGroupAddReq) (res *pt.SellerPtGroupEditRes, err error) {
	input := entity.ProductGroup{}

	if err := gconv.Scan(req, &input); err != nil {
		return nil, err
	}
	input.StoreId = service.BizCtx().GetStoreId(ctx)

	var _, errSrv = service.ProductGroup().Add(ctx, &input)

	if errSrv != nil {
		return nil, errSrv
	}

	return &pt.SellerPtGroupEditRes{}, nil
}

// Edit 编辑分类
func (c *cSellerPtGroup) Edit(ctx context.Context, req *pt.SellerPtGroupEditReq) (res *pt.SellerPtGroupEditRes, err error) {
	group, errGet := service.ProductGroup().Get(ctx, req.GroupId)
	if errGet != nil {
		return nil, errGet
	}
	if group != nil && group.StoreId != service.BizCtx().GetStoreId(ctx) {
		return nil, gerror.NewCode(code.AuthNoDataWPerm)
	}
	input := entity.ProductGroup{}
	if err := gconv.Scan(req, &input); err != nil {
		return nil, err
	}
	input.StoreId = service.BizCtx().GetStoreId(ctx)

	var _, errSrv = service.ProductGroup().Edit(ctx, &input)

	if errSrv != nil {
		return nil, errSrv
	}

	return &pt.SellerPtGroupEditRes{}, nil
}

// EditState 编辑分类
func (c *cSellerPtGroup) EditState(ctx context.Context, req *pt.SellerPtGroupEditStateReq) (res *pt.SellerPtGroupEditStateRes, err error) {
	var errSrv = service.ProductGroup().EditState(ctx, req.GroupId, req.GroupIsEnable)

	if errSrv != nil {
		return nil, errSrv
	}

	return &pt.SellerPtGroupEditStateRes{}, nil
}

// EditSort 编辑分类
func (c *cSellerPtGroup) EditSort(ctx context.Context, req *pt.SellerPtGroupEditSortReq) (res *pt.SellerPtGroupEditSortRes, err error) {
	var errSrv = service.ProductGroup().EditSort(ctx, req.GroupId, req.GroupSort)

	if errSrv != nil {
		return nil, errSrv
	}

	return &pt.SellerPtGroupEditSortRes{}, nil
}

func (c *cSellerPtGroup) Up(ctx context.Context, req *pt.SellerPtGroupEditUpReq) (res *pt.SellerPtGroupEditSortRes, err error) {
	var errSrv = service.ProductGroup().EditUpSort(ctx, req.GroupId)

	if errSrv != nil {
		return nil, errSrv
	}

	return &pt.SellerPtGroupEditSortRes{}, nil
}
func (c *cSellerPtGroup) Down(ctx context.Context, req *pt.SellerPtGroupEditDownReq) (res *pt.SellerPtGroupEditSortRes, err error) {
	var errSrv = service.ProductGroup().EditDownSort(ctx, req.GroupId)

	if errSrv != nil {
		return nil, errSrv
	}

	return &pt.SellerPtGroupEditSortRes{}, nil
}

// Remove 删除分类
func (c *cSellerPtGroup) Remove(ctx context.Context, req *pt.SellerPtGroupRemoveReq) (res *pt.SellerPtGroupRemoveRes, err error) {
	group, errGet := service.ProductGroup().Gets(ctx, req.GroupId)
	if errGet != nil {
		return nil, errGet
	}
	if group == nil {
		return nil, gerror.NewCode(code.AuthNoDataWPerm)
	}
	for _, v := range group {
		if v.StoreId != service.BizCtx().GetStoreId(ctx) {
			return nil, gerror.NewCode(code.AuthNoDataWPerm)
		}
	}

	var errSrv = service.ProductGroup().Remove(ctx, req.GroupId)

	if errSrv != nil {
		return nil, errSrv
	}

	res = &pt.SellerPtGroupRemoveRes{}

	return
}
