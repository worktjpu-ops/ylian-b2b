package shop

import (
	"context"
	"fmt"

	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"yinglianai.com/internal/model/do"

	"github.com/gogf/gf/v2/util/gconv"
	"yinglianai.com/api/shop"
	"yinglianai.com/internal/model"
	"yinglianai.com/internal/service"
)

var (
	SellerCustomer = cSellerCustomer{}
)

type cSellerCustomer struct{}

func (c *cSellerCustomer) List(ctx context.Context, req *shop.SellerCustomerListReq) (res *shop.SellerCustomerListRes, err error) {
	input := model.SearchCustomerListInput{}

	if errScan := gconv.Scan(req, &input); errScan != nil {
		return nil, errScan
	}

	input.StoreId = service.BizCtx().GetStoreId(ctx)
	input.IsShowVisibleScope = true
	var result, errList = service.StoreCustomer().GetListForSeller(ctx, &input)

	if errList != nil {
		return nil, errList
	}

	if errScan := gconv.Scan(result, &res); errScan != nil {
		return nil, errScan
	}

	return
}

func (c *cSellerCustomer) GetAll(ctx context.Context, req *shop.SellerGetAllSimpleCustomersReq) (res *shop.SellerGetAllSimpleCustomersRes, err error) {
	input := model.SimpleCustomerInput{}

	if errScan := gconv.Scan(req, &input); errScan != nil {
		return nil, errScan
	}
	input.StoreId = service.BizCtx().GetStoreId(ctx)

	var result, errList = service.StoreCustomer().GetAllSimpleCustomerForSeller(ctx, &input)

	if errList != nil {
		return nil, errList
	}

	res = (*shop.SellerGetAllSimpleCustomersRes)(&result)

	return
}
func (c *cSellerCustomer) ExportList(ctx context.Context, req *shop.SellerCustomerExportListReq) (res *shop.SellerCustomerTplRes, err error) {
	input := model.SearchCustomerListInput{}

	if errScan := gconv.Scan(req, &input); errScan != nil {
		return nil, errScan
	}

	input.StoreId = service.BizCtx().GetStoreId(ctx)
	var errList = service.StoreCustomer().ExportListForSeller(ctx, &input)

	if errList != nil {
		return nil, errList
	}

	return &shop.SellerCustomerTplRes{}, nil
}

func (c *cSellerCustomer) Detail(ctx context.Context, req *shop.SellerCustomerDetailReq) (res *shop.SellerCustomerDetailRes, err error) {

	var result, errList = service.StoreCustomer().GetCustomerDetail(ctx, service.BizCtx().GetStoreId(ctx), req.BuyerStoreId)

	if errList != nil {
		return nil, errList
	}

	if result == nil {
		return nil, nil
	}
	res = (*shop.SellerCustomerDetailRes)(result)
	return
}

// DownloadTpl 下载模板
func (c *cSellerCustomer) DownloadTpl(ctx context.Context, req *shop.SellerCustomerTplReq) (res *shop.SellerCustomerTplRes, err error) {

	errSrv := service.StoreCustomer().DownloadTpl(ctx)
	if errSrv != nil {
		return nil, errSrv
	}
	return &shop.SellerCustomerTplRes{}, nil
}

// ImportCustomer 分享码生成
func (c *cSellerCustomer) ImportCustomer(ctx context.Context, req *shop.SellerCustomerImportExcelReq) (res *shop.SellerCustomerImportExcelRes, err error) {
	// 店铺是否审核通过
	if errState := service.StoreInfo().IsCertPassed(ctx, service.BizCtx().GetStoreId(ctx)); errState != nil {
		return nil, errState
	}
	result, errSrv := service.StoreCustomer().ImportCustomer(ctx)
	if errSrv != nil {
		return nil, errSrv
	}
	res = (*shop.SellerCustomerImportExcelRes)(result)
	return res, nil
}

// Add 新增客户
func (c *cSellerCustomer) Add(ctx context.Context, req *shop.SellerCustomerAddReq) (res *shop.SellerCustomerAddRes, err error) {
	// 店铺是否审核通过
	if errState := service.StoreInfo().IsCertPassed(ctx, service.BizCtx().GetStoreId(ctx)); errState != nil {
		return nil, errState
	}

	input := model.CustomerAddInput{}
	errScan := gconv.Scan(req, &input)
	if errScan != nil {
		return nil, errScan
	}
	input.StoreId = service.BizCtx().GetStoreId(ctx)
	input.SellerId = service.BizCtx().GetUserId(ctx)

	var errAdd = service.StoreCustomer().AddCustomer(ctx, &input)

	if errAdd != nil {
		return nil, errAdd
	}

	res = &shop.SellerCustomerAddRes{}
	return res, nil
}

// Edit 编辑客户
func (c *cSellerCustomer) Edit(ctx context.Context, req *shop.SellerCustomerEditReq) (res *shop.SellerCustomerEditRes, err error) {
	// 店铺是否审核通过
	if errState := service.StoreInfo().IsCertPassed(ctx, service.BizCtx().GetStoreId(ctx)); errState != nil {
		return nil, errState
	}

	input := model.CustomerEditInput{}
	errScan := gconv.Scan(req, &input)
	if errScan != nil {
		return nil, errScan
	}
	input.StoreId = service.BizCtx().GetStoreId(ctx)
	input.SellerId = service.BizCtx().GetUserId(ctx)

	var errEdit = service.StoreCustomer().EditCustomer(ctx, &input)

	if errEdit != nil {
		return nil, errEdit
	}

	// 获取采购商管理员的UserId和手机号
	role, errRole := service.StoreRole().GetByKey(ctx, req.BuyerStoreId, "Admin")
	if errRole != nil {
		return res, errRole
	}
	userRole, errUserRole := service.UserRoleCompany().Find(ctx, &do.UserRoleCompanyListInput{
		Where: do.UserRoleCompany{
			RoleId:  role.RoleId,
			StoreId: role.StoreId,
		},
	})
	if errUserRole != nil || len(userRole) == 0 {
		return res, errUserRole
	}
	userBase, errUserBase := service.UserBase().Get(ctx, userRole[0].UserId)
	if errUserBase != nil || userBase == nil {
		g.Log().Error(ctx, "用户不存在", errUserBase, userBase)
		return nil, gerror.New("用户不存在")
	}
	//  手机号跟原来的不一样，才执行绑定
	if userBase.UserAccount != req.Phone {
		// 绑定新手机号
		errReBindMobile := service.User().ReBindMobileForce(ctx, userBase, "+86", req.Phone)
		if errReBindMobile != nil {
			return res, errReBindMobile
		}
	}

	res = &shop.SellerCustomerEditRes{}
	return res, nil
}

func (c *cSellerCustomer) TxtAdd(ctx context.Context, req *shop.SellerCustomerTxtAddReq) (res *shop.SellerCustomerTxtAddRes, err error) {
	// 店铺是否审核通过
	if errState := service.StoreInfo().IsCertPassed(ctx, service.BizCtx().GetStoreId(ctx)); errState != nil {
		return nil, errState
	}

	input := model.CustomerTxtAddInput{}

	if errScan := gconv.Scan(req, &input); errScan != nil {
		return nil, errScan
	}
	input.StoreId = service.BizCtx().GetStoreId(ctx)
	input.SellerId = service.BizCtx().GetUserId(ctx)

	var result, errAdd = service.StoreCustomer().AddCustomerAtTxt(ctx, &input)

	if errAdd != nil {
		return nil, errAdd
	}

	res = (*shop.SellerCustomerTxtAddRes)(result)
	return res, nil
}

func (c *cSellerCustomer) TxtPreview(ctx context.Context, req *shop.SellerCustomerTxtPreviewReq) (res *shop.SellerCustomerTxtPreviewRes, err error) {
	// 店铺是否审核通过
	if errState := service.StoreInfo().IsCertPassed(ctx, service.BizCtx().GetStoreId(ctx)); errState != nil {
		return nil, errState
	}

	input := model.CustomerTxtAddInput{}

	if errScan := gconv.Scan(req, &input); errScan != nil {
		return nil, errScan
	}

	var result, errAdd = service.StoreCustomer().PreViewAtTxt(ctx, &input)

	if errAdd != nil {
		return nil, errAdd
	}

	res = (*shop.SellerCustomerTxtPreviewRes)(result)
	return res, nil
}

func (c *cSellerCustomer) BindBuyer(ctx context.Context, req *shop.SellerBindBuyerReq) (res *shop.SellerBindBuyerRes, err error) {
	// 店铺是否审核通过
	if errState := service.StoreInfo().IsCertPassed(ctx, service.BizCtx().GetStoreId(ctx)); errState != nil {
		return nil, errState
	}

	input := model.BatchBindBuyerInput{}

	if errScan := gconv.Scan(req, &input); errScan != nil {
		return nil, errScan
	}
	input.StoreId = service.BizCtx().GetStoreId(ctx)
	input.SellerId = service.BizCtx().GetUserId(ctx)
	input.Scene = "SellerBind"

	var errAdd = service.StoreCustomer().BatchBindStore(ctx, &input)

	if errAdd != nil {
		return nil, errAdd
	}

	return res, nil
}

func (c *cSellerCustomer) UnBindBuyer(ctx context.Context, req *shop.SellerUnBindBuyerReq) (res *shop.SellerUnBindBuyerRes, err error) {
	// 店铺是否审核通过
	if errState := service.StoreInfo().IsCertPassed(ctx, service.BizCtx().GetStoreId(ctx)); errState != nil {
		return nil, errState
	}

	input := model.BatchBindBuyerInput{}

	if errScan := gconv.Scan(req, &input); errScan != nil {
		return nil, errScan
	}
	input.StoreId = service.BizCtx().GetStoreId(ctx)
	input.SellerId = service.BizCtx().GetUserId(ctx)

	var errUnBind = service.StoreCustomer().UnBatchBindStore(ctx, &input)

	if errUnBind != nil {
		return nil, errUnBind
	}

	return res, nil
}

// Remove 删除地址
func (c *cSellerCustomer) Remove(ctx context.Context, req *shop.SellerCustomerRemoveReq) (res *shop.SellerCustomerRemoveRes, err error) {
	// 店铺是否审核通过
	if errState := service.StoreInfo().IsCertPassed(ctx, service.BizCtx().GetStoreId(ctx)); errState != nil {
		return nil, errState
	}
	var _, errRemove = service.StoreCustomer().Remove(ctx, req.Ids)

	if errRemove != nil {
		return nil, errRemove
	}

	res = &shop.SellerCustomerRemoveRes{}

	return
}

func (c *cSellerCustomer) CertAdd(ctx context.Context, req *shop.SellerCustomerCertEditReq) (res *shop.SellerCustomerCertEditRes, err error) {
	// 店铺是否审核通过
	if errState := service.StoreInfo().IsCertPassed(ctx, service.BizCtx().GetStoreId(ctx)); errState != nil {
		return nil, errState
	}

	input := model.CustomerCertEditInput{}
	errScan := gconv.Scan(req, &input)
	if errScan != nil {
		return nil, errScan
	}
	input.StoreId = service.BizCtx().GetStoreId(ctx)

	var errAdd = service.StoreCustomer().EditCertInfo(ctx, &input)

	if errAdd != nil {
		return nil, errAdd
	}

	res = &shop.SellerCustomerCertEditRes{}
	return res, nil
}

func (c *cSellerCustomer) Cert(ctx context.Context, req *shop.SellerCustomerCertReq) (res *shop.SellerCustomerCertRes, err error) {
	// 店铺是否审核通过
	if errState := service.StoreInfo().IsCertPassed(ctx, service.BizCtx().GetStoreId(ctx)); errState != nil {
		return nil, errState
	}

	var result, errAdd = service.StoreCustomer().GetCertInfo(ctx, service.BizCtx().GetStoreId(ctx), req.BuyerStoreId)

	if errAdd != nil {
		return nil, errAdd
	}
	if result == nil {
		return nil, nil
	}
	res = (*shop.SellerCustomerCertRes)(result)
	return res, nil
}

func (c *cSellerCustomer) CertRecord(ctx context.Context, req *shop.SellerCustomerCertRecordReq) (res *shop.SellerCustomerCertRecordRes, err error) {
	input := model.CustomerCertRecordListInput{}

	if errScan := gconv.Scan(req, &input); errScan != nil {
		return nil, errScan
	}

	input.StoreId = service.BizCtx().GetStoreId(ctx)
	var result, errList = service.StoreCustomer().GetCertRecordList(ctx, &input)

	if errList != nil {
		return nil, errList
	}

	if errScan := gconv.Scan(result, &res); errScan != nil {
		return nil, errScan
	}

	return
}

func (c *cSellerCustomer) DownloadCertTpl(ctx context.Context, req *shop.SellerCustomerCertTplReq) (res *shop.SellerCustomerTplRes, err error) {
	input := model.SearchCustomerListInput{}

	if errScan := gconv.Scan(req, &input); errScan != nil {
		return nil, errScan
	}

	input.StoreId = service.BizCtx().GetStoreId(ctx)
	errSrv := service.StoreCustomer().ExportCertTpl(ctx, &input)
	if errSrv != nil {
		return nil, errSrv
	}
	return &shop.SellerCustomerTplRes{}, nil
}

func (c *cSellerCustomer) ImportCustomerCert(ctx context.Context, req *shop.SellerCustomerCertImportExcelReq) (res *shop.SellerCustomerImportExcelRes, err error) {
	// 店铺是否审核通过
	if errState := service.StoreInfo().IsCertPassed(ctx, service.BizCtx().GetStoreId(ctx)); errState != nil {
		return nil, errState
	}
	result, errSrv := service.StoreCustomer().ImportCustomerCert(ctx)
	if errSrv != nil {
		return nil, errSrv
	}
	res = (*shop.SellerCustomerImportExcelRes)(result)
	return res, nil
}

// Settlement 编辑客户结算信息
func (c *cSellerCustomer) Settlement(ctx context.Context, req *shop.SellerCustomerSettlementReq) (res *shop.SellerCustomerSettlementRes, err error) {
	// 店铺是否审核通过
	if errState := service.StoreInfo().IsCertPassed(ctx, service.BizCtx().GetStoreId(ctx)); errState != nil {
		return nil, errState
	}

	input := model.CustomerSettlementInput{}
	errScan := gconv.Scan(req, &input)
	if errScan != nil {
		return nil, errScan
	}
	input.StoreId = service.BizCtx().GetStoreId(ctx)

	// 设置额外信息
	errCredit := service.StoreConfig().SetCreditAmount(ctx, &model.StoreConfigEditInput{
		MyStoreId:       input.StoreId,
		CustomerStoreId: input.BuyerStoreId,
		Value:           fmt.Sprintf("%f", input.CreditAmount),
	})
	if errCredit != nil {
		return nil, errCredit
	}
	errSettlementType := service.StoreConfig().SetSettlementType(ctx, &model.StoreConfigEditInput{
		MyStoreId:       input.StoreId,
		CustomerStoreId: input.BuyerStoreId,
		Value:           input.SettlementType,
	})
	if errSettlementType != nil {
		return nil, errSettlementType
	}
	orderAudit := "0"
	if input.OrderAutoAudit == true {
		orderAudit = "1"
	}
	errOrderAudit := service.StoreConfig().SetOrderAutoAudit(ctx, &model.StoreConfigEditInput{
		MyStoreId:       input.StoreId,
		CustomerStoreId: input.BuyerStoreId,
		Value:           orderAudit,
	})
	if errOrderAudit != nil {
		return nil, errOrderAudit
	}

	res = &shop.SellerCustomerSettlementRes{}
	return res, nil
}
func (c *cSellerCustomer) SetCustomerVisible(ctx context.Context, req *shop.SellerSetCustomerVisibleReq) (res *shop.SellerSetCustomerVisibleRes, err error) {
	// 店铺是否审核通过
	if errState := service.StoreInfo().IsCertPassed(ctx, service.BizCtx().GetStoreId(ctx)); errState != nil {
		return nil, errState
	}
	input := &model.AddCustomerVisibleScopeInput{}

	if errScan := gconv.Scan(req, &input); errScan != nil {
		return nil, errScan
	}
	input.StoreId = service.BizCtx().GetStoreId(ctx)

	errSrv := service.StoreCustomerScope().Save(ctx, input)
	if errSrv != nil {
		return nil, errSrv
	}

	return res, nil
}
