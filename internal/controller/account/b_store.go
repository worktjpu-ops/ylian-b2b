package account

import (
	"context"

	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/util/gconv"
	"yinglianai.com/api/account"
	"yinglianai.com/internal/consts"
	"yinglianai.com/internal/model"
	"yinglianai.com/internal/model/do"
	"yinglianai.com/internal/service"
	"yinglianai.com/utility/code"
)

var (
	BuyerStore = cBuyerStore{}
)

type cBuyerStore struct{}

// Add 创建门店，给采购商集团使用
func (c *cBuyerStore) Add(ctx context.Context, req *account.BuyerMyStoreAddReq) (res *account.BuyerMyStoreAddRes, err error) {
	//判断是否为集团采购商，如果不是集团采购商，则不允许创建门店
	isCompany := service.StoreBase().IsCompany(ctx, service.BizCtx().GetStoreTpe(ctx))
	if !isCompany {
		return nil, gerror.NewCode(code.AuthNoDataWPerm)
	}

	// 是否审核通过，审核通过，才允许创建门店。 同时，门店也自动审核通过。
	if errState := service.StoreInfo().IsCertPassed(ctx, service.BizCtx().GetStoreId(ctx)); errState != nil {
		return nil, errState
	}

	input := model.StoreCreateInput{}

	if errScan := gconv.Scan(req, &input); errScan != nil {
		return nil, errScan
	}
	input.StoreType = consts.StoreTypeBuyer
	storeId, errSrv := service.StoreBase().Add(ctx, &input)
	if errSrv != nil {
		return nil, errSrv
	}

	if storeId == 0 {
		return nil, gerror.NewCode(code.StoreNoExists)
	}

	storeInfo := &do.StoreInfo{
		StoreId:      storeId,
		StoreStateId: consts.StoreStateWaitAudit,
		StoreCertId:  consts.StoreCertWaitCert,
	}

	if _, errStoreInfo := service.StoreInfo().Edit(ctx, storeInfo); errStoreInfo != nil {
		return nil, errStoreInfo
	}

	auditIn := &model.StoreAuditInput{
		StoreId:     storeId,
		State:       consts.StoreStateAuditPassed,
		AuditRemark: "已认证通过的集团，其创建门店自动审核通过",
	}
	if err := service.StoreInfo().AuditState(ctx, auditIn); err != nil {
		return nil, err
	}

	//员工绑定到门店（非必填，前端选择了员工，才做绑定）
	if len(req.EmployeeIds) > 0 {
		errEmployee := service.StoreEmployee().BindStoreEmployeeByIds(ctx, storeId, req.EmployeeIds)
		if errEmployee != nil {
			return nil, errEmployee
		}
	}

	res = &account.BuyerMyStoreAddRes{StoreId: storeId}
	return res, nil
}

// Edit 编辑店铺
func (c *cBuyerStore) Edit(ctx context.Context, req *account.BuyerMyStoreEditReq) (res *account.BuyerMyStoreEditRes, err error) {
	if err := service.StoreCompany().CheckBelongToMeFromCtx(ctx, req.StoreId); err != nil {
		return nil, err
	}

	input := model.StoreEditInput{}

	if errScan := gconv.Scan(req, &input); errScan != nil {
		return nil, errScan
	}

	errSrv := service.StoreBase().Edit(ctx, &input)
	if errSrv != nil {
		return nil, errSrv
	}
	res = &account.BuyerMyStoreEditRes{}
	return res, nil
}

// EditInfo 编辑门店信息
func (c *cBuyerStore) EditInfo(ctx context.Context, req *account.BuyerMyStoreEditInfoReq) (res *account.BuyerMyStoreEditInfoRes, err error) {
	storeInfo := &do.StoreInfo{
		StoreId:          service.BizCtx().GetStoreId(ctx),
		CompanyContacter: req.CompanyContacter,
		CompanyPhone:     req.CompanyPhone,
		//StoreProvinceId:  req.StoreProvinceId,
		//StoreProvince:    req.StoreProvince,
		//StoreCityId:      req.StoreCityId,
		//StoreCity:        req.StoreCity,
		//StoreCountyId:    req.StoreCountyId,
		//StoreCounty:      req.StoreCounty,
		//StoreAddress:     req.StoreAddress,
	}

	if _, errStoreInfo := service.StoreInfo().Edit(ctx, storeInfo); errStoreInfo != nil {
		return nil, errStoreInfo
	}

	res = &account.BuyerMyStoreEditInfoRes{}
	return res, nil
}

// Audit 审核店铺
func (c *cBuyerStore) Audit(ctx context.Context, req *account.BuyerMyStoreAuditReq) (res *account.BuyerMyStoreAuditRes, err error) {
	if err := service.StoreCompany().CheckBelongToMeFromCtx(ctx, req.StoreId); err != nil {
		return nil, err
	}

	input := model.BuyerStoreAuditInput{}

	if errScan := gconv.Scan(req, &input); errScan != nil {
		return nil, errScan
	}

	errSrv := service.StoreBase().BuyerAudit(ctx, &input)
	if errSrv != nil {
		return nil, errSrv
	}
	res = &account.BuyerMyStoreAuditRes{}
	return res, nil
}

// Remove 删除店铺
func (c *cBuyerStore) Remove(ctx context.Context, req *account.BuyerMyStoreRemoveReq) (res *account.BuyerMyStoreRemoveRes, err error) {
	for i := range req.Ids {
		if err := service.StoreCompany().CheckBelongToMeFromCtx(ctx, req.Ids[i]); err != nil {
			return nil, err
		}
	}
	var errSrv = service.StoreBase().Remove(ctx, req.Ids)

	if errSrv != nil {
		return nil, errSrv
	}

	res = &account.BuyerMyStoreRemoveRes{}

	return
}

// MyStoreList 店铺列表
func (c *cBuyerStore) MyStoreList(ctx context.Context, req *account.BuyerMyStoreListReq) (res *account.BuyerMyStoreListRes, err error) {
	input := model.StoreVoInput{}
	if err := gconv.Scan(req, &input); err != nil {
		return nil, err
	}

	var result, errSrv = service.StoreBase().GetMyStoreList(ctx, &input)

	if errSrv != nil {
		return nil, errSrv
	}

	res = (*account.BuyerMyStoreListRes)(result)

	return
}

// MyStoreListByUser 店铺列表
func (c *cBuyerStore) MyStoreListByUser(ctx context.Context, req *account.BuyerMyStoreListByUserReq) (res *account.BuyerMyStoreListByUserRes, err error) {

	var result, errSrv = service.StoreBase().GetMyStoreListByUser(ctx)

	if errSrv != nil {
		return nil, errSrv
	}

	if err := gconv.Scan(result, &res); err != nil {
		return nil, err
	}

	return
}

// GetStoreDetail 店铺
func (c *cBuyerStore) GetStoreDetail(ctx context.Context, req *account.BuyerMyStoreReq) (res *account.BuyerMyStoreRes, err error) {
	if err := service.StoreCompany().CheckBelongToMeFromCtx(ctx, req.StoreId); err != nil {
		return nil, gerror.NewCode(code.AuthNoDataRPerm)
	}

	var result, errSrv = service.StoreBase().GetStoreDetail(ctx, req.StoreId)

	if errSrv != nil {
		return nil, errSrv
	}

	res = (*account.BuyerMyStoreRes)(result)

	return res, nil
}
