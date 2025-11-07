package sys

import (
	"context"

	"github.com/gogf/gf/v2/util/gconv"
	"yinglianai.com/api/sys"
	"yinglianai.com/internal/model/do"
	"yinglianai.com/internal/service"
)

// Add 新增菜单
func (c *cConfig) DistrictAdd(ctx context.Context, req *sys.DistrictBaseAddReq) (res *sys.DistrictBaseEditRes, err error) {

	input := do.DistrictBase{}
	gconv.Scan(req, &input)

	var result, error = service.DistrictBase().Add(ctx, &input)
	//var result, error = service.DistrictBase().Edit(ctx, req)

	if error != nil {
		err = error
	}

	res = &sys.DistrictBaseEditRes{
		DistrictId: result,
	}

	return
}

// Edit 编辑菜单
func (c *cConfig) DistrictEdit(ctx context.Context, req *sys.DistrictBaseEditReq) (res *sys.DistrictBaseEditRes, err error) {

	input := do.DistrictBase{}
	gconv.Scan(req, &input)

	var result, error = service.DistrictBase().Edit(ctx, &input)
	//var result, error = service.DistrictBase().Edit(ctx, req)

	if error != nil {
		err = error
	}

	res = &sys.DistrictBaseEditRes{
		DistrictId: result,
	}

	return
}

// Remove 删除菜单
func (c *cConfig) DistrictRemove(ctx context.Context, req *sys.DistrictBaseRemoveReq) (res *sys.DistrictBaseRemoveRes, err error) {

	var _, error = service.DistrictBase().Remove(ctx, req.DistrictId)

	/*
		input := do.DistrictBase{}
		input.DistrictBaseTime = gtime.Now()
		input.DistrictBaseId = req.DistrictBaseId[0]
		input.DistrictBaseSort = 0

		var _, error = service.DistrictBase().Edit(ctx, &input)
	*/

	if error != nil {
		err = error
	}

	res = &sys.DistrictBaseRemoveRes{}

	return
}
