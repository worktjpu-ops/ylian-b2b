package shop

import (
	"context"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/util/gconv"
	"yinglianai.com/api/shop"
	"yinglianai.com/internal/consts"
	"yinglianai.com/internal/dao"
	"yinglianai.com/internal/model"
	"yinglianai.com/internal/model/do"
	"yinglianai.com/internal/service"
	"yinglianai.com/utility/core/ml"
)

var (
	SellerEntry = cSellerEntry{}
)

type cSellerEntry struct{}

func (c *cSellerEntry) EntryRecord(ctx context.Context, req *shop.SellerEntryRecordListReq) (res *shop.SellerEntryRecordListRes, err error) {
	input := do.StoreInfoListInput{}
	if err := gconv.Scan(req, &input); err != nil {
		return nil, err
	}

	var result, errSrv = service.StoreEntry().GetEntryRecordList(ctx, &input)

	if errSrv != nil {
		return nil, errSrv
	}

	if err := gconv.Scan(result, &res); err != nil {
		return nil, err
	}

	return
}

func (c *cSellerEntry) GetEntryDetail(ctx context.Context, req *shop.SellerEntryReq) (res *shop.SellerEntryRes, err error) {

	var result, errSrv = service.StoreEntry().GetMySellerEntry(ctx, service.BizCtx().GetStoreId(ctx))

	if errSrv != nil {
		return nil, errSrv
	}

	res = (*shop.SellerEntryRes)(result)

	return res, nil
}

func (c *cSellerEntry) GetEntryCache(ctx context.Context, req *shop.SellerEntryCacheReq) (res *shop.SellerEntryCacheRes, err error) {

	var result, errSrv = service.StoreEntry().GetEntryCache(ctx, service.BizCtx().GetUserId(ctx))

	if errSrv != nil {
		return nil, errSrv
	}

	res = (*shop.SellerEntryCacheRes)(result)

	return res, nil
}

func (c *cSellerEntry) AddCache(ctx context.Context, req *shop.SellerEntryAddCacheReq) (res *shop.SellerEntryAddCacheRes, err error) {
	input := model.SellerStoreEntryInput{}

	if errScan := gconv.Scan(req.Data, &input); errScan != nil {
		return nil, errScan
	}
	input.CompanyType = consts.CompanyTypeEnterprise
	input.UserId = service.BizCtx().GetUserId(ctx)

	errSrv := service.StoreEntry().SaveEntryCache(ctx, input.UserId, &input)
	if errSrv != nil {
		return nil, errSrv
	}
	res = &shop.SellerEntryAddCacheRes{}
	return res, nil
}

// FirstEntry 首次提交企业认证
func (c *cSellerEntry) FirstEntry(ctx context.Context, req *shop.SellerEntryAddReq) (res *shop.SellerEntryAddRes, err error) {

	input := model.SellerStoreEntryInput{}
	req.AuditEnterprise.BankAccountName = "对公账户"

	if errScan := gconv.Scan(req, &input); errScan != nil {
		return nil, errScan
	}
	if errScan := gconv.Scan(req.AuditEnterprise, &input.AuditEnterprise); errScan != nil {
		return nil, errScan
	}
	if errScan := gconv.Scan(req.Collaboration, &input.Collaboration); errScan != nil {
		return nil, errScan
	}
	input.CompanyType = consts.CompanyTypeEnterprise
	input.UserId = service.BizCtx().GetUserId(ctx)
	input.AuditEnterprise.ShortName = input.AuditEnterprise.SignName
	input.AuditEnterprise.ContactName = req.CompanyContacter

	errSrv := service.StoreEntry().SellerAddEntry(ctx, &input)
	if errSrv != nil {
		return nil, errSrv
	}
	res = &shop.SellerEntryAddRes{}
	return res, nil
}

// ReEntry 重新提交企业认证
func (c *cSellerEntry) ReEntry(ctx context.Context, req *shop.SellerEntryEditReq) (res *shop.SellerEntryAddRes, err error) {
	input := model.SellerStoreEntryInput{}
	req.AuditEnterprise.BankAccountName = "对公账户"

	if errScan := gconv.Scan(req, &input); errScan != nil {
		return nil, errScan
	}

	if errScan := gconv.Scan(req.AuditEnterprise, &input.AuditEnterprise); errScan != nil {
		return nil, errScan
	}
	if errScan := gconv.Scan(req.Collaboration, &input.Collaboration); errScan != nil {
		return nil, errScan
	}
	input.CompanyType = consts.CompanyTypeEnterprise
	input.StoreId = service.BizCtx().GetStoreId(ctx)
	input.UserId = service.BizCtx().GetUserId(ctx)
	input.AuditEnterprise.ShortName = input.AuditEnterprise.SignName
	input.AuditEnterprise.ContactName = req.CompanyContacter

	errSrv := service.StoreEntry().SellerEditEntry(ctx, &input)
	if errSrv != nil {
		return nil, errSrv
	}
	res = &shop.SellerEntryAddRes{}
	return res, nil
}

func (c *cSellerEntry) GetCoCity(ctx context.Context, req *shop.SellerEntryCoCityReq) (res *shop.SellerEntryCoCityRes, err error) {

	q := &do.CoCityListInput{}
	var result, errSrv = service.CoCity().Find(ctx, q)

	if errSrv != nil {
		return nil, errSrv
	}

	if result == nil {
		return nil, nil
	}
	res = (*shop.SellerEntryCoCityRes)(&result)

	return res, nil
}

// YeepayBackList 易宝支付总行编码列表
func (c *cSellerEntry) YeepayBackList(ctx context.Context, req *shop.SellerYeepayBackListReq) (res *shop.SellerYeepayBackListRes, err error) {

	query := &do.YeepayBankListInput{}
	if errScan := gconv.Scan(req, &query); errScan != nil {
		return nil, errScan
	}
	if !g.IsEmpty(req.Search) {
		query.WhereLike = append(query.WhereLike, &ml.WhereExt{
			Column: dao.YeepayBank.Columns().BankName,
			Val:    "%" + req.Search + "%",
			Symbol: ml.LIKE,
		})
	}
	if !g.IsEmpty(req.BankCode) {
		query.WhereExt = append(query.WhereExt, &ml.WhereExt{
			Column: dao.YeepayBank.Columns().BankCode,
			Val:    req.BankCode,
			Symbol: ml.EQ,
		})
	}
	var result, errSrv = service.YeepayBank().List(ctx, query)

	if errSrv != nil {
		return nil, errSrv
	}

	if errScan := gconv.Scan(result, &res); errScan != nil {
		return nil, errScan
	}

	return res, nil
}

func (c *cSellerEntry) YeepayBackBranch(ctx context.Context, req *shop.SellerYeepayBackBranchListReq) (res *shop.SellerYeepayBackBranchListRes, err error) {

	query := &do.YeepayBankBranchListInput{}
	if errScan := gconv.Scan(req, &query); errScan != nil {
		return nil, errScan
	}
	if !g.IsEmpty(req.Search) {
		query.WhereLike = append(query.WhereLike, &ml.WhereExt{
			Column: dao.YeepayBankBranch.Columns().BankBranchName,
			Val:    "%" + req.Search + "%",
			Symbol: ml.LIKE,
		})
	}
	if !g.IsEmpty(req.BankCode) {
		query.WhereExt = append(query.WhereExt, &ml.WhereExt{
			Column: dao.YeepayBankBranch.Columns().BankCode,
			Val:    req.BankCode,
			Symbol: ml.EQ,
		})
	}
	var result, errSrv = service.YeepayBankBranch().List(ctx, query)

	if errSrv != nil {
		return nil, errSrv
	}

	if errScan := gconv.Scan(result, &res); errScan != nil {
		return nil, errScan
	}

	return res, nil
}

// ReEntry 重新提交企业认证
func (c *cSellerEntry) Test(ctx context.Context, req *shop.SellerEntryTestReq) (res *shop.SellerEntryTestRes, err error) {
	input := &model.StoreAuditInput{
		StoreId:     req.StoreId,
		State:       req.State,
		AuditRemark: req.Remark,
	}

	errSrv := service.StoreInfo().AuditState(ctx, input)
	if errSrv != nil {
		return nil, errSrv
	}
	res = &shop.SellerEntryTestRes{}
	return res, nil
}
