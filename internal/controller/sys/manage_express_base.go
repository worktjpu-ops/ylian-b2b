package sys

import (
	"context"

	"github.com/gogf/gf/v2/util/gconv"
	"yinglianai.com/api/sys"
	"yinglianai.com/internal/model/do"
	"yinglianai.com/internal/service"
	"yinglianai.com/utility/core/ml"
)

var (
	ExpressBase = cExpressBase{}
)

type cExpressBase struct{}

// =================== 管理端使用 =========================

func (c *cExpressBase) GetExpressList(ctx context.Context, req *sys.GetExpressListReq) (res *sys.GetExpressListRes, err error) {
	input := do.ExpressBaseListInput{}

	if errScan := gconv.Scan(req, &input); errScan != nil {
		return nil, errScan
	}

	var result, errSrv = service.ExpressBase().List(ctx, &input)

	if errSrv != nil {
		return nil, errSrv
	}

	if errScan := gconv.Scan(result, &res); errScan != nil {
		return nil, errScan
	}

	return
}

func (c *cExpressBase) List(ctx context.Context, req *sys.ExpressBaseListReq) (res *sys.ExpressBaseListRes, err error) {
	input := do.ExpressBaseListInput{}

	if errScan := gconv.Scan(req, &input); errScan != nil {
		return nil, errScan
	}

	errConv := ml.ConvertReqToInputWhere(req, &input.Where, &input.WhereExt)
	if errConv != nil {
		return nil, errConv
	}

	var result, errSrv = service.ExpressBase().List(ctx, &input)

	if errSrv != nil {
		return nil, errSrv
	}

	if errScan := gconv.Scan(result, &res); errScan != nil {
		return nil, errScan
	}

	return
}

// Add 新增菜单
func (c *cExpressBase) Add(ctx context.Context, req *sys.ExpressBaseAddReq) (res *sys.ExpressBaseEditRes, err error) {

	input := do.ExpressBase{}

	if errScan := gconv.Scan(req, &input); errScan != nil {
		return nil, errScan
	}

	var result, errSrv = service.ExpressBase().Add(ctx, &input)

	if errSrv != nil {
		return nil, errSrv
	}

	res = &sys.ExpressBaseEditRes{
		ExpressId: result,
	}

	return
}

// Edit 编辑菜单
func (c *cExpressBase) Edit(ctx context.Context, req *sys.ExpressBaseEditReq) (res *sys.ExpressBaseEditRes, err error) {

	input := do.ExpressBase{}

	if errScan := gconv.Scan(req, &input); errScan != nil {
		return nil, errScan
	}

	var result, errSrv = service.ExpressBase().Edit(ctx, &input)

	if errSrv != nil {
		return nil, errSrv
	}

	res = &sys.ExpressBaseEditRes{
		ExpressId: result,
	}

	return
}

// Remove 删除菜单
func (c *cExpressBase) Remove(ctx context.Context, req *sys.ExpressBaseRemoveReq) (res *sys.ExpressBaseRemoveRes, err error) {

	var _, errSrv = service.ExpressBase().Remove(ctx, req.ExpressId)

	/*
		input := do.ExpressBase{}
		input.ExpressBaseTime = gtime.Now()
		input.ExpressBaseId = req.ExpressBaseId[0]
		input.ExpressBaseSort = 0

		var _, error = service.ExpressBase().Edit(ctx, &input)
	*/

	if errSrv != nil {
		return nil, errSrv
	}

	res = &sys.ExpressBaseRemoveRes{}

	return
}
