package account

import (
	"context"

	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/util/gconv"
	"yinglianai.com/api/account"
	"yinglianai.com/internal/consts"
	"yinglianai.com/internal/dao"
	"yinglianai.com/internal/model"
	"yinglianai.com/internal/model/do"
	"yinglianai.com/internal/service"
	"yinglianai.com/utility/code"
	"yinglianai.com/utility/core/ml"
)

var (
	SellerEmployee = cSellerEmployee{}
)

type cSellerEmployee struct{}

// List 员工列表
func (c *cSellerEmployee) List(ctx context.Context, req *account.SellerMyEmployeeListReq) (res *account.SellerMyEmployeeListRes, err error) {
	input := model.MyEmployeeListInput{}
	if err := gconv.Scan(req, &input); err != nil {
		return nil, err
	}

	input.StoreId = service.BizCtx().GetStoreId(ctx)

	var result, errSrv = service.StoreEmployee().GetMyEmployeeList(ctx, &input)

	if errSrv != nil {
		return nil, errSrv
	}

	res = (*account.SellerMyEmployeeListRes)(result)

	return
}

// Get 员工详情
func (c *cSellerEmployee) Get(ctx context.Context, req *account.SellerMyEmployeeReq) (res *account.SellerMyEmployeeRes, err error) {

	var result, errSrv = service.StoreEmployee().GetMyEmployee(ctx, req.EmployeeId)

	if errSrv != nil {
		return nil, errSrv
	}
	if result.StoreId != service.BizCtx().GetStoreId(ctx) {
		return nil, gerror.NewCode(code.AuthNoDataRPerm)
	}
	res = (*account.SellerMyEmployeeRes)(result)

	return res, nil
}

// Add 员工详情
func (c *cSellerEmployee) Add(ctx context.Context, req *account.SellerMyEmployeeAddReq) (res *account.SellerMyEmployeeAddRes, err error) {
	input := model.EmployeeAddInput{}

	if errScan := gconv.Scan(req, &input); errScan != nil {
		return nil, errScan
	}
	input.StoreId = service.BizCtx().GetStoreId(ctx)
	input.StoreGroupId = service.BizCtx().GetStoreGroupId(ctx)
	input.UserType = consts.UserTypeSeller

	errSrv := service.StoreEmployee().AddSellerEmployee(ctx, &input)
	if errSrv != nil {
		return nil, errSrv
	}
	res = &account.SellerMyEmployeeAddRes{}

	return res, nil
}

// Edit 员工详情
func (c *cSellerEmployee) Edit(ctx context.Context, req *account.SellerMyEmployeeEditReq) (res *account.SellerMyEmployeeEditRes, err error) {
	if errCheck := c.check(ctx, []int64{req.EmployeeId}); errCheck != nil {
		return nil, errCheck
	}

	input := model.EmployeeEditInput{}

	if errScan := gconv.Scan(req, &input); errScan != nil {
		return nil, errScan
	}

	errSrv := service.StoreEmployee().EditSellerEmployee(ctx, &input)
	if errSrv != nil {
		return nil, errSrv
	}
	res = &account.SellerMyEmployeeEditRes{}

	return res, nil
}

// Remove 员工详情
func (c *cSellerEmployee) Remove(ctx context.Context, req *account.SellerMyEmployeeRemoveReq) (res *account.SellerMyEmployeeRemoveRes, err error) {
	if errCheck := c.check(ctx, req.Ids); errCheck != nil {
		return nil, errCheck
	}

	group, errGet := service.StoreEmployee().Get(ctx, req.Ids)
	if errGet != nil {
		return nil, errGet
	}
	if group != nil && group.StoreId != service.BizCtx().GetStoreId(ctx) {
		return nil, gerror.NewCode(code.AuthNoDataWPerm)
	}

	var _, errSrv = service.StoreEmployee().Remove(ctx, req.Ids)

	if errSrv != nil {
		return nil, errSrv
	}

	res = &account.SellerMyEmployeeRemoveRes{}

	return
}

func (c *cSellerEmployee) check(ctx context.Context, ids []int64) error {
	in := do.StoreEmployeeListInput{
		Where: do.StoreEmployee{StoreId: service.BizCtx().GetStoreId(ctx)},
		BaseList: ml.BaseList{
			WhereExt: []*ml.WhereExt{
				{Column: dao.StoreEmployee.Columns().EmployeeId, Val: ids, Symbol: ml.IN},
			},
		},
	}
	ret, errFind := service.StoreEmployee().Find(ctx, &in)
	if errFind == nil && len(ret) > 0 {
		for i := range ret {
			if ret[i].StoreId != service.BizCtx().GetStoreId(ctx) {
				return gerror.NewCode(code.AuthNoDataWPerm)
			}
		}
	}

	return nil
}
