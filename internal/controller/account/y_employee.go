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
	YlEmployee = cYlEmployee{}
)

type cYlEmployee struct{}

// List 员工列表
func (c *cYlEmployee) List(ctx context.Context, req *account.YlMyEmployeeListReq) (res *account.YlMyEmployeeListRes, err error) {
	input := model.MyEmployeeListInput{}
	if err := gconv.Scan(req, &input); err != nil {
		return nil, err
	}

	input.StoreId = service.BizCtx().GetStoreId(ctx)

	var result, errSrv = service.StoreEmployee().GetMyEmployeeList(ctx, &input)

	if errSrv != nil {
		return nil, errSrv
	}

	res = (*account.YlMyEmployeeListRes)(result)

	return
}

// Get 员工详情
func (c *cYlEmployee) Get(ctx context.Context, req *account.YlMyEmployeeReq) (res *account.YlMyEmployeeRes, err error) {

	var result, errSrv = service.StoreEmployee().GetMyEmployee(ctx, req.EmployeeId)

	if errSrv != nil {
		return nil, errSrv
	}
	if result.StoreId != service.BizCtx().GetStoreId(ctx) {
		return nil, gerror.NewCode(code.AuthNoDataRPerm)
	}
	res = (*account.YlMyEmployeeRes)(result)

	return res, nil
}

// Add 员工详情
func (c *cYlEmployee) Add(ctx context.Context, req *account.YlMyEmployeeAddReq) (res *account.YlMyEmployeeAddRes, err error) {
	input := model.EmployeeAddInput{}

	if errScan := gconv.Scan(req, &input); errScan != nil {
		return nil, errScan
	}
	input.StoreId = service.BizCtx().GetStoreId(ctx)
	input.StoreGroupId = service.BizCtx().GetStoreGroupId(ctx)
	input.UserType = consts.UserTypeAdmin

	errSrv := service.YlStoreEmployee().AddEmployee(ctx, &input)
	if errSrv != nil {
		return nil, errSrv
	}
	res = &account.YlMyEmployeeAddRes{}

	return res, nil
}

// Edit 员工详情
func (c *cYlEmployee) Edit(ctx context.Context, req *account.YlMyEmployeeEditReq) (res *account.YlMyEmployeeEditRes, err error) {
	if errCheck := c.check(ctx, []int64{req.EmployeeId}); errCheck != nil {
		return nil, errCheck
	}

	input := model.EmployeeEditInput{}

	if errScan := gconv.Scan(req, &input); errScan != nil {
		return nil, errScan
	}

	errSrv := service.YlStoreEmployee().EditEmployee(ctx, &input)
	if errSrv != nil {
		return nil, errSrv
	}
	res = &account.YlMyEmployeeEditRes{}

	return res, nil
}

// Remove 员工详情
func (c *cYlEmployee) Remove(ctx context.Context, req *account.YlMyEmployeeRemoveReq) (res *account.YlMyEmployeeRemoveRes, err error) {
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

	var _, errSrv = service.YlStoreEmployee().RemoveEmployee(ctx, req.Ids)

	if errSrv != nil {
		return nil, errSrv
	}

	res = &account.YlMyEmployeeRemoveRes{}

	return
}

func (c *cYlEmployee) check(ctx context.Context, ids []int64) error {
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
