package account

import (
	"context"

	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/util/gconv"
	"yinglianai.com/api/account"
	"yinglianai.com/internal/model"
	"yinglianai.com/internal/service"
	"yinglianai.com/utility/code"
)

var (
	SellerRole = cSellerRole{}
)

type cSellerRole struct{}

// List 角色列表
func (c *cSellerRole) List(ctx context.Context, req *account.SellerMyRoleListReq) (res *account.SellerMyRoleListRes, err error) {
	input := model.StoreVoInput{}
	if err := gconv.Scan(req, &input); err != nil {
		return nil, err
	}

	var result, errSrv = service.StoreRole().GetMyList(ctx, &input)

	if errSrv != nil {
		return nil, errSrv
	}

	if err := gconv.Scan(result, &res); err != nil {
		return nil, err
	}

	return res, nil
}

// Get 角色详情
func (c *cSellerRole) Get(ctx context.Context, req *account.SellerMyRoleReq) (res *account.SellerMyRoleRes, err error) {
	var result, errSrv = service.StoreRole().Get(ctx, req.RoleId)

	if errSrv != nil {
		return nil, errSrv
	}

	if result.StoreId != service.BizCtx().GetStoreId(ctx) {
		return nil, gerror.NewCode(code.AuthNoDataRPerm)
	}
	res = (*account.SellerMyRoleRes)(result)

	return res, nil
}

// Add 角色详情
func (c *cSellerRole) Add(ctx context.Context, req *account.SellerMyRoleAddReq) (res *account.SellerMyRoleAddRes, err error) {
	//todo
	return res, nil
}

// Edit 角色详情
func (c *cSellerRole) Edit(ctx context.Context, req *account.SellerMyRoleEditReq) (res *account.SellerMyRoleEditRes, err error) {
	//todo
	return res, nil
}
