package account

import (
	"context"

	"github.com/gogf/gf/v2/util/gconv"
	"yinglianai.com/api/account"
	"yinglianai.com/internal/model"
	"yinglianai.com/internal/service"
)

var (
	SellerEmployeeScope = cSellerEmployeeScope{}
)

type cSellerEmployeeScope struct{}

func (c *cSellerEmployeeScope) Save(ctx context.Context, req *account.SellerEmployeeScopeReq) (res *account.SellerEmployeeScopeRes, err error) {
	input := model.AddEmployeeScopeInput{}
	if err := gconv.Scan(req, &input); err != nil {
		return nil, err
	}

	input.StoreId = service.BizCtx().GetStoreId(ctx)

	var errSrv = service.StoreEmployeeScope().Save(ctx, &input)

	if errSrv != nil {
		return nil, errSrv
	}

	return
}
func (c *cSellerEmployeeScope) Get(ctx context.Context, req *account.SellerGetEmployeeScopeReq) (res *account.SellerGetEmployeeScopeRes, err error) {

	result, errSrv := service.StoreEmployeeScope().Get(ctx, req.UserId, service.BizCtx().GetStoreId(ctx))

	if errSrv != nil {
		return nil, errSrv
	}
	res = (*account.SellerGetEmployeeScopeRes)(result)
	return
}
