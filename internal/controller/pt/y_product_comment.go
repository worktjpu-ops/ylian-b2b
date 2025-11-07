package pt

import (
	"context"

	"yinglianai.com/internal/model"
	"yinglianai.com/utility/core/ml"

	"github.com/gogf/gf/v2/util/gconv"
	"yinglianai.com/api/pt"
	"yinglianai.com/internal/model/do"
	"yinglianai.com/internal/service"
)

var (
	YlProductComment = cYlProductComment{}
)

type cYlProductComment struct{}

func (c *cYlProductComment) List(ctx context.Context, req *pt.YlPtCommentListReq) (res *pt.YlPtCommentListRes, err error) {
	input := model.ProductCommentListInput{}
	if err := gconv.Scan(req, &input); err != nil {
		return nil, err
	}

	if err := ml.ConvertReqToInputWhere(req, &input.Where, &input.WhereExt); err != nil {
		return nil, err
	}

	result, errSrv := service.ProductComment().GetList(ctx, &input)

	if errSrv != nil {
		return nil, errSrv
	}

	if err := gconv.Scan(result, &res); err != nil {
		return nil, err
	}

	return
}

// Add 新增菜单
func (c *cYlProductComment) Add(ctx context.Context, req *pt.YlPtCommentAddReq) (res *pt.YlPtCommentEditRes, err error) {

	input := do.ProductComment{}
	if err := gconv.Scan(req, &input); err != nil {
		return nil, err
	}

	var result, errSrv = service.ProductComment().Add(ctx, &input)

	if errSrv != nil {
		return nil, errSrv
	}

	res = &pt.YlPtCommentEditRes{
		CommentId: result,
	}

	return
}

// Edit 编辑菜单
func (c *cYlProductComment) Edit(ctx context.Context, req *pt.YlPtCommentEditReq) (res *pt.YlPtCommentEditRes, err error) {

	input := do.ProductComment{}
	if err := gconv.Scan(req, &input); err != nil {
		return nil, err
	}

	var result, errSrv = service.ProductComment().Edit(ctx, &input)

	if errSrv != nil {
		return nil, errSrv
	}

	res = &pt.YlPtCommentEditRes{
		CommentId: result,
	}

	return
}

// Remove 删除菜单
func (c *cYlProductComment) Remove(ctx context.Context, req *pt.YlPtCommentRemoveReq) (res *pt.YlPtCommentRemoveRes, err error) {

	var _, errSrv = service.ProductComment().Remove(ctx, req.CommentId)

	if errSrv != nil {
		return nil, errSrv
	}

	res = &pt.YlPtCommentRemoveRes{}

	return
}

// EditState 状态修改
func (c *cYlProductComment) EditState(ctx context.Context, req *pt.YlPtCommentEditStateReq) (res *pt.YlPtCommentEditStateRes, err error) {

	input := do.ProductComment{}
	if err := gconv.Scan(req, &input); err != nil {
		return nil, err
	}

	input.CommentId = req.CommentId

	_, err = service.ProductComment().Edit(ctx, &input)

	if err != nil {
		err = err
	}

	return
}
